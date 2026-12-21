package app

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	aliaspkg "github.com/sqlrs/cli/internal/alias"
)

func TestScanVarArgsAllSpellings(t *testing.T) {
	args := []string{"-f", "x.sql", "-v", "a=1", "-vb=2", "--set", "c=3", "--set=d=4", "--variable", "e=5", "--variable=f=6", "-v", "noequals", "-v"}
	got := map[string]string{}
	for _, ref := range scanVarArgs(args) {
		got[ref.name] = ref.value
	}
	want := map[string]string{"a": "1", "b": "2", "c": "3", "d": "4", "e": "5", "f": "6"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	refs := scanVarArgs([]string{"-v", "a=1", "-vb=2"})
	if refs[0].start != 0 || refs[0].end != 2 || refs[1].start != 2 || refs[1].end != 3 {
		t.Fatalf("spans = %+v", refs)
	}
	if len(scanVarArgs([]string{"-v", "=x", "--set=", "-v="})) != 0 {
		t.Fatal("assignments without a name are not variables")
	}
}

func TestParseVarOnlyArgs(t *testing.T) {
	got, err := parseVarOnlyArgs([]string{"-v", "a=1", "--set=b=2", "-vc=3"}, "prepare")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"-v", "a=1", "-v", "b=2", "-v", "c=3"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for _, bad := range [][]string{{}, {"-c", "select 1"}, {"-v", "a=1", "-f", "x.sql"}, {"-v", "noequals"}} {
		_, err := parseVarOnlyArgs(bad, "plan")
		if err == nil || !strings.Contains(err.Error(), "plan aliases do not accept inline tool args") {
			t.Fatalf("%v: expected rejection, got %v", bad, err)
		}
	}
}

func fileParams() []aliaspkg.Param {
	return []aliaspkg.Param{{Name: "seed", Type: "int"}, {Name: "seed_file", Type: "file"}}
}

func TestMapFileParamValuesTouchesOnlyFileParameters(t *testing.T) {
	args := []string{"-f", "x.sql", "-v", "seed=1", "-vseed_file=data/a.csv", "-X"}
	got, err := mapFileParamValues(args, fileParams(), func(v string) (string, error) { return "<" + v + ">", nil })
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"-f", "x.sql", "-v", "seed=1", "-v", "seed_file=<data/a.csv>", "-X"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	same, err := mapFileParamValues(args, []aliaspkg.Param{{Name: "seed", Type: "int"}}, nil)
	if err != nil || !reflect.DeepEqual(same, args) {
		t.Fatalf("no file params must leave args untouched: %v %v", same, err)
	}
	boom := errors.New("boom")
	if _, err := mapFileParamValues(args, fileParams(), func(string) (string, error) { return "", boom }); err != boom {
		t.Fatalf("err = %v", err)
	}
}

func TestAbsolutizeFileParams(t *testing.T) {
	base := filepath.Join(string(filepath.Separator), "ws", "alias")
	abs := filepath.Join(string(filepath.Separator), "elsewhere", "b.csv")
	args := []string{"-v", "seed_file=data/a.csv", "-v", "seed_file=" + abs, "-v", "seed_file=", "-v", "seed=1"}
	got := absolutizeFileParams(args, fileParams(), base)
	want := []string{"-v", "seed_file=" + filepath.Join(base, "data", "a.csv"), "-v", "seed_file=" + abs, "-v", "seed_file=", "-v", "seed=1"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestResolveFileParams(t *testing.T) {
	root := t.TempDir()
	inside := filepath.Join(root, "data", "..", "data", "a.csv")
	args := []string{"-v", "seed_file=" + inside, "-v", "seed=1"}

	got, err := resolveFileParams(args, fileParams(), root, nil)
	if err != nil || got[1] != "seed_file="+filepath.Join(root, "data", "a.csv") {
		t.Fatalf("got %v, %v", got, err)
	}
	converted, err := resolveFileParams(args, fileParams(), root, func(p string) (string, error) { return "/mnt" + p, nil })
	if err != nil || !strings.HasPrefix(converted[1], "seed_file=/mnt") {
		t.Fatalf("converted = %v, %v", converted, err)
	}
	if _, err := resolveFileParams(args, fileParams(), root, func(string) (string, error) { return "", errors.New("conv") }); err == nil {
		t.Fatal("converter error must surface")
	}
	if _, err := resolveFileParams([]string{"-v", "seed_file=relative.csv"}, fileParams(), root, nil); err == nil || !strings.Contains(err.Error(), "must be absolute") {
		t.Fatalf("relative path: %v", err)
	}
	if _, err := resolveFileParams([]string{"-v", "seed_file=" + filepath.Join(filepath.Dir(root), "other.csv")}, fileParams(), root, nil); err == nil || !strings.Contains(err.Error(), "outside the workspace") {
		t.Fatalf("outside path: %v", err)
	}
	same, err := resolveFileParams([]string{"-v", "seed=1"}, nil, root, nil)
	if err != nil || len(same) != 2 {
		t.Fatalf("no params: %v %v", same, err)
	}
}

func TestAssignsFileParam(t *testing.T) {
	if !assignsFileParam([]string{"-v", "seed_file=x"}, fileParams()) {
		t.Fatal("expected true")
	}
	if assignsFileParam([]string{"-v", "seed=1"}, fileParams()) || assignsFileParam([]string{"-v", "seed_file=x"}, nil) {
		t.Fatal("expected false")
	}
}

func TestToClientParams(t *testing.T) {
	if toClientParams(nil) != nil {
		t.Fatal("nil declaration must stay nil")
	}
	d, lo := "5", "1"
	got := toClientParams([]aliaspkg.Param{{Name: "n", Type: "int", Default: &d, Min: &lo, Values: []string{"x"}}})
	if len(got) != 1 || got[0].Name != "n" || *got[0].Default != "5" || *got[0].Min != "1" || got[0].Values[0] != "x" {
		t.Fatalf("got %+v", got)
	}
}

func TestAliasPrepareArgs(t *testing.T) {
	aliasPath := filepath.Join(string(filepath.Separator), "ws", "db", "x.prep.s9s.yaml")
	cwd := filepath.Join(string(filepath.Separator), "ws", "run")
	alias := aliaspkg.Definition{Kind: "psql", Args: []string{"-v", "seed_file=seed.csv", "-f", "gen.sql"}, Params: fileParams()}
	got := aliasPrepareArgs(alias, aliasPath, cwd, []string{"-v", "seed_file=in/cli.csv", "-v", "seed=7"})
	want := []string{
		"-v", "seed_file=" + filepath.Join("/ws", "db", "seed.csv"), "-f", filepath.Join("/ws", "db", "gen.sql"),
		"-v", "seed_file=" + filepath.Join("/ws", "run", "in", "cli.csv"), "-v", "seed=7",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	lb := aliaspkg.Definition{Kind: "lb", Args: []string{"update"}}
	if got := aliasPrepareArgs(lb, aliasPath, cwd, []string{"-v", "a=1"}); len(got) != 1 {
		t.Fatalf("liquibase aliases take no variables: %v", got)
	}
}

func TestParsePrepareAndPlanAliasArgsCollectVars(t *testing.T) {
	prepare, _, err := parsePrepareAliasArgs([]string{"--no-watch", "chinook", "--", "-v", "seed=42", "--set=users=5"})
	if err != nil || prepare.Ref != "chinook" || !reflect.DeepEqual(prepare.Vars, []string{"-v", "seed=42", "-v", "users=5"}) {
		t.Fatalf("prepare: %+v, %v", prepare, err)
	}
	plan, _, err := parsePlanAliasArgs([]string{"chinook", "--", "-v", "seed=42"})
	if err != nil || plan.Ref != "chinook" || !reflect.DeepEqual(plan.Vars, []string{"-v", "seed=42"}) {
		t.Fatalf("plan: %+v, %v", plan, err)
	}
	if _, _, err := parsePrepareAliasArgs([]string{"--", "-v", "a=1"}); err == nil || !strings.Contains(err.Error(), "missing prepare alias ref") {
		t.Fatalf("vars without a ref: %v", err)
	}
	if _, _, err := parsePlanAliasArgs([]string{"chinook", "--"}); err == nil {
		t.Fatal("an empty tail after -- must be rejected")
	}
}

type capturedPrepare struct {
	Params   []map[string]any `json:"params"`
	PsqlArgs []string         `json:"psql_args"`
}

func prepareCaptureServer(t *testing.T, captured *capturedPrepare, plan bool) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/prepare-jobs":
			body, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(body, captured)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusAccepted)
			_, _ = io.WriteString(w, `{"job_id":"job-1","status_url":"/v1/prepare-jobs/job-1","events_url":"/v1/prepare-jobs/job-1/events"}`)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/prepare-jobs/job-1/events":
			w.Header().Set("Content-Type", "application/x-ndjson")
			_, _ = io.WriteString(w, `{"type":"status","ts":"2026-01-24T00:00:00Z","status":"succeeded"}`+"\n")
		case r.Method == http.MethodGet && r.URL.Path == "/v1/prepare-jobs/job-1":
			w.Header().Set("Content-Type", "application/json")
			if plan {
				_, _ = io.WriteString(w, `{"job_id":"job-1","status":"succeeded","plan_only":true,"prepare_kind":"psql","image_id":"image","prepare_args_normalized":"-c select 1","tasks":[{"task_id":"plan","type":"plan","planner_kind":"psql"}]}`)
				return
			}
			_, _ = io.WriteString(w, `{"job_id":"job-1","status":"succeeded","result":{"dsn":"dsn","instance_id":"inst","state_id":"state","image_id":"image","prepare_kind":"psql","prepare_args_normalized":"-c select 1"}}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

const paramsAlias = `kind: psql
image: image
params:
  users:
    type: int
    default: 1000
  response_probability:
    type: decimal
    default: 0.20
  statement_timeout:
    type: string
    default: "0"
    impact: execution
  seed:
    type: int
args:
  - -c
  - select 1
`

func runWithStdout(t *testing.T, args []string) (string, error) {
	t.Helper()
	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	defer func() { os.Stdout = oldStdout }()
	runErr := Run(args)
	_ = w.Close()
	data, _ := io.ReadAll(r)
	return string(data), runErr
}

func TestPrepareAliasSendsDeclarationAndVariables(t *testing.T) {
	temp := t.TempDir()
	setTestDirs(t, temp)
	var captured capturedPrepare
	server := prepareCaptureServer(t, &captured, false)
	defer server.Close()
	workspace := writeAliasWorkspace(t, temp, server.URL)
	writePrepareAliasFile(t, workspace, "freelance.prep.s9s.yaml", paramsAlias)
	withWorkingDir(t, workspace)

	if _, err := runWithStdout(t, []string{"--workspace", workspace, "prepare", "freelance", "--", "-v", "seed=042", "-v", "users=5"}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(captured.Params) != 4 {
		t.Fatalf("params = %+v", captured.Params)
	}
	byName := map[string]map[string]any{}
	for _, p := range captured.Params {
		byName[p["name"].(string)] = p
	}
	if byName["users"]["default"] != "1000" || byName["users"]["type"] != "int" {
		t.Fatalf("users = %+v", byName["users"])
	}
	if byName["response_probability"]["default"] != "0.20" {
		t.Fatalf("the default literal must survive: %+v", byName["response_probability"])
	}
	if timeout := byName["statement_timeout"]; timeout["type"] != "string" || timeout["impact"] != nil {
		t.Fatalf("legacy impact must not be sent: %+v", timeout)
	}
	if seed := byName["seed"]; seed["type"] != "int" || seed["default"] != nil || len(seed) != 2 {
		t.Fatalf("seed should have only name and type: %+v", seed)
	}
	wantArgs := []string{"-c", "select 1", "-v", "seed=042", "-v", "users=5"}
	if !reflect.DeepEqual(captured.PsqlArgs, wantArgs) {
		t.Fatalf("psql_args = %v, want %v", captured.PsqlArgs, wantArgs)
	}
}

func TestPrepareAliasParamFlagSendsValueAndDeclaration(t *testing.T) {
	temp := t.TempDir()
	setTestDirs(t, temp)
	var captured capturedPrepare
	server := prepareCaptureServer(t, &captured, false)
	defer server.Close()
	workspace := writeAliasWorkspace(t, temp, server.URL)
	writePrepareAliasFile(t, workspace, "freelance.prep.s9s.yaml", paramsAlias)
	withWorkingDir(t, workspace)

	if _, err := runWithStdout(t, []string{"--workspace", workspace, "prepare", "freelance", "-p", "users=050", "--param=seed=42"}); err != nil {
		t.Fatal(err)
	}
	if want := []string{"-c", "select 1", "-v", "users=050", "-v", "seed=42"}; !reflect.DeepEqual(captured.PsqlArgs, want) {
		t.Fatalf("psql_args = %v, want %v", captured.PsqlArgs, want)
	}
	for _, spec := range captured.Params {
		if spec["name"] == "users" && spec["type"] == "int" {
			return
		}
	}
	t.Fatalf("missing YAML declaration for users in %v", captured.Params)
}

func TestPlanAliasSendsDeclarationAndVariables(t *testing.T) {
	temp := t.TempDir()
	setTestDirs(t, temp)
	var captured capturedPrepare
	server := prepareCaptureServer(t, &captured, true)
	defer server.Close()
	workspace := writeAliasWorkspace(t, temp, server.URL)
	writePrepareAliasFile(t, workspace, "freelance.prep.s9s.yaml", paramsAlias)
	withWorkingDir(t, workspace)

	if _, err := runWithStdout(t, []string{"--workspace", workspace, "--output=json", "plan", "freelance", "--", "-v", "seed=7"}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(captured.Params) != 4 || !reflect.DeepEqual(captured.PsqlArgs, []string{"-c", "select 1", "-v", "seed=7"}) {
		t.Fatalf("captured = %+v", captured)
	}
}

func TestPrepareAliasWithFileParameterResolvesPath(t *testing.T) {
	temp := t.TempDir()
	setTestDirs(t, temp)
	var captured capturedPrepare
	server := prepareCaptureServer(t, &captured, false)
	defer server.Close()
	workspace := writeAliasWorkspace(t, temp, server.URL)
	writePrepareAliasFile(t, workspace, "load.prep.s9s.yaml", "kind: psql\nimage: image\nparams:\n  seed_file:\n    type: file\nargs:\n  - -c\n  - select 1\n")
	data := filepath.Join(workspace, "data")
	if err := os.MkdirAll(data, 0o700); err != nil {
		t.Fatal(err)
	}
	withWorkingDir(t, data)

	if _, err := runWithStdout(t, []string{"--workspace", workspace, "prepare", "../load", "--", "-v", "seed_file=a.csv"}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	want := "seed_file=" + filepath.Join(data, "a.csv")
	if len(captured.PsqlArgs) != 4 || captured.PsqlArgs[3] != want {
		t.Fatalf("psql_args = %v, want value %s", captured.PsqlArgs, want)
	}

	outside := filepath.Join(filepath.Dir(workspace), "outside.csv")
	_, err := runWithStdout(t, []string{"--workspace", workspace, "prepare", "../load", "--", "-v", "seed_file=" + outside})
	if err == nil || !strings.Contains(err.Error(), "outside the workspace") {
		t.Fatalf("a file outside the workspace must be rejected: %v", err)
	}
}

func TestPrepareAliasStillRejectsToolArgs(t *testing.T) {
	temp := t.TempDir()
	setTestDirs(t, temp)
	workspace := writeAliasWorkspace(t, temp, "http://example.invalid")
	writePrepareAliasFile(t, workspace, "freelance.prep.s9s.yaml", paramsAlias)
	for _, tail := range [][]string{{"--"}, {"--", "-f", "x.sql"}, {"--", "-v", "seed=1", "-c", "select 2"}} {
		args := append([]string{"--workspace", workspace, "prepare", "freelance"}, tail...)
		if err := Run(args); err == nil || !strings.Contains(err.Error(), "prepare aliases do not accept inline tool args") {
			t.Fatalf("%v: expected rejection, got %v", tail, err)
		}
	}
}
