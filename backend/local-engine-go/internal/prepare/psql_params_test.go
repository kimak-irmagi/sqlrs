package prepare

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sqlrs/engine-local/internal/params"
	"github.com/sqlrs/engine-local/internal/store"
)

func strp(s string) *string { return &s }

func pilotDeclaration() []params.Spec {
	return []params.Spec{
		{Name: "users", Type: params.TypeInt, Default: strp("1000")},
		{Name: "orders_per_user", Type: params.TypeInt, Default: strp("10")},
		{Name: "response_probability", Type: params.TypeDecimal, Default: strp("0.2")},
		{Name: "seed", Type: params.TypeInt, Required: true},
		{Name: "statement_timeout", Type: params.TypeString},
	}
}

func TestSplitPsqlVarsAllSpellings(t *testing.T) {
	args := []string{
		"-v", "a=1", "-vb=2", "--set", "c=3", "--set=d=4", "--variable", "e=5", "--variable=f=6",
		"-f", "x.sql", "-v", "ON_ERROR_STOP=1", "-v", "noequals", "-v",
	}
	vars, rest := splitPsqlVars(args)
	got := map[string]string{}
	for _, v := range vars {
		got[v.Name] = v.Raw
		if v.Source != params.SourceCLI {
			t.Fatalf("source = %q", v.Source)
		}
	}
	want := map[string]string{"a": "1", "b": "2", "c": "3", "d": "4", "e": "5", "f": "6"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("vars = %v, want %v", got, want)
	}
	wantRest := []string{"-f", "x.sql", "-v", "ON_ERROR_STOP=1", "-v", "noequals", "-v"}
	if !reflect.DeepEqual(rest, wantRest) {
		t.Fatalf("rest = %v, want %v", rest, wantRest)
	}
}

func TestSplitPsqlVarsKeepsValueWithEqualsAndStopsAtDoubleDash(t *testing.T) {
	vars, rest := splitPsqlVars([]string{"-v", "q=a=b", "--set=r=", "--", "-v", "z=1"})
	if len(vars) != 2 || vars[0].Raw != "a=b" || vars[1].Raw != "" {
		t.Fatalf("vars = %+v", vars)
	}
	if !reflect.DeepEqual(rest, []string{"--", "-v", "z=1"}) {
		t.Fatalf("rest = %v", rest)
	}
	for _, bad := range [][]string{{"--set=ON_ERROR_STOP=1"}, {"--variable=on_error_stop=1"}, {"-v=x"}, {"-v", "=x"}} {
		if v, r := splitPsqlVars(bad); len(v) != 0 || !reflect.DeepEqual(r, bad) {
			t.Fatalf("%v must not be a parameter: vars=%v rest=%v", bad, v, r)
		}
	}
}

func TestBindPsqlParamsUnchangedWithoutParameters(t *testing.T) {
	args := []string{"-f", "x.sql", "-v", "ON_ERROR_STOP=1"}
	got, err := bindPsqlParams(args, nil, false)
	if err != nil || !reflect.DeepEqual(got.args, args) || got.digest != "" {
		t.Fatalf("unexpected result: %+v, %v", got, err)
	}
}

func TestBindPsqlParamsRewritesToCanonicalFirst(t *testing.T) {
	args := []string{"-f", "x.sql", "-v", "seed=042", "-v", "users=01000"}
	got, err := bindPsqlParams(args, pilotDeclaration(), false)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"-v", "orders_per_user=10", "-v", "response_probability=0.2", "-v", "seed=42", "-v", "users=1000",
		"-f", "x.sql",
	}
	if !reflect.DeepEqual(got.args, want) {
		t.Fatalf("args = %v, want %v", got.args, want)
	}
	if got.digest == "" {
		t.Fatalf("expected a digest: %+v", got)
	}
}

func TestBindPsqlParamsReportsAllErrors(t *testing.T) {
	_, err := bindPsqlParams([]string{"-v", "users=1e3", "-v", "usres=5"}, pilotDeclaration(), false)
	verr, ok := err.(ValidationError)
	if !ok || verr.Code != "invalid_argument" {
		t.Fatalf("err = %#v", err)
	}
	for _, want := range []string{"missing_required", "type_mismatch", "unknown_parameter"} {
		if !strings.Contains(verr.Details, want) {
			t.Fatalf("details %q lack %s", verr.Details, want)
		}
	}
}

func TestBindPsqlParamsFileVariable(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "seed.csv")
	if err := os.WriteFile(file, []byte("a,b\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	specs := []params.Spec{{Name: "seed_file", Type: params.TypeFile}}
	got, err := bindPsqlParams([]string{"-v", "seed_file=" + file}, specs, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := got.fileVars["seed_file"]; !ok || !reflect.DeepEqual(got.filePaths, []string{file}) {
		t.Fatalf("file vars/paths: %+v", got)
	}
	if _, err := bindPsqlParams([]string{"-v", "seed_file=relative.csv"}, specs, false); err == nil {
		t.Fatal("a relative file path must be rejected")
	}
}

func TestMapFileVarArgs(t *testing.T) {
	root := t.TempDir()
	mount := &scriptMount{HostRoot: root, ContainerRoot: containerScriptsRoot}
	file := filepath.Join(root, "data", "seed.csv")
	args := []string{"-v", "seed_file=" + file, "-v", "users=5", "-X", "-v"}
	got, err := mapFileVarArgs(args, mount, map[string]struct{}{"seed_file": {}})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"-v", "seed_file=/sqlrs/scripts/data/seed.csv", "-v", "users=5", "-X", "-v"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	same, err := mapFileVarArgs(args, mount, nil)
	if err != nil || !reflect.DeepEqual(same, args) {
		t.Fatalf("no file vars must leave args unchanged: %v %v", same, err)
	}
	if _, err := mapFileVarArgs(args, nil, map[string]struct{}{"seed_file": {}}); err == nil {
		t.Fatal("a file variable needs a script mount")
	}
	if _, err := mapFileVarArgs([]string{"-v", "seed_file=/elsewhere/x.csv"}, mount, map[string]struct{}{"seed_file": {}}); err == nil {
		t.Fatal("a file outside the script root must be rejected")
	}
}

func TestIsPsqlSpecialVar(t *testing.T) {
	for _, name := range []string{"AUTOCOMMIT", "ECHO", "VERBOSITY"} {
		if !isPsqlSpecialVar(name) {
			t.Fatalf("%s must be special", name)
		}
	}
	for _, name := range []string{"users", "autocommit", "ON_ERROR_STOP"} {
		if isPsqlSpecialVar(name) {
			t.Fatalf("%s must not be special", name)
		}
	}
}

// Backward compatibility B1: without parameters the task hash is the legacy one.
func TestPsqlTaskHashWithParamsKeepsLegacyHash(t *testing.T) {
	legacy := psqlTaskHash("psql", "content", "engine")
	if got := psqlTaskHashWithParams("psql", "content", "engine", ""); got != legacy {
		t.Fatalf("empty params digest changed the hash: %s vs %s", got, legacy)
	}
	withParams := psqlTaskHashWithParams("psql", "content", "engine", "abc")
	if withParams == legacy {
		t.Fatal("a params digest must change the hash")
	}
	if withParams == psqlTaskHashWithParams("psql", "content", "engine", "abd") {
		t.Fatal("different params digests must give different hashes")
	}
}

// The params section is framed like the engine's state hasher, so the two stay in sync.
func TestParamsDigestUsesStateHasherFraming(t *testing.T) {
	bound, diags := params.Bind(nil, []params.Supplied{{Name: "users", Raw: "5"}}, params.BindOptions{})
	if len(diags) != 0 {
		t.Fatal(diags)
	}
	h := newStateHasher()
	h.write("params_schema", params.SchemaTag)
	h.write("param:users", "string:5")
	if got := bound.Digest(); got != h.sum() {
		t.Fatalf("digest framing diverged from stateHasher: %s vs %s", got, h.sum())
	}
}

func taskHashFor(t *testing.T, req Request) string {
	t.Helper()
	mgr := newManager(t, &fakeStore{})
	prepared, err := mgr.prepareRequest(req)
	if err != nil {
		t.Fatalf("prepareRequest: %v", err)
	}
	hash, errResp := mgr.computeTaskHash(prepared)
	if errResp != nil {
		t.Fatalf("computeTaskHash: %+v", errResp)
	}
	return hash
}

func psqlRequest(args ...string) Request {
	return Request{PrepareKind: "psql", ImageID: "image-1", PsqlArgs: append(args, "-c", "select :users")}
}

func withDecl(req Request) Request {
	req.Params = pilotDeclaration()
	return req
}

// Without parameters the identity of an existing recipe does not change.
func TestTaskHashWithoutParametersIsLegacy(t *testing.T) {
	mgr := newManager(t, &fakeStore{})
	prepared, err := mgr.prepareRequest(Request{PrepareKind: "psql", ImageID: "image-1", PsqlArgs: []string{"-c", "select 1"}})
	if err != nil {
		t.Fatal(err)
	}
	digest, err := computePsqlContentDigest(prepared.psqlInputs, prepared.psqlWorkDir)
	if err != nil {
		t.Fatal(err)
	}
	got, errResp := mgr.computeTaskHash(prepared)
	if errResp != nil || got != psqlTaskHash("psql", digest.hash, mgr.version) {
		t.Fatalf("legacy identity changed: %s (%+v)", got, errResp)
	}
}

// Previously a false cache hit: -v values did not take part in the identity.
func TestTaskHashDependsOnVariableValues(t *testing.T) {
	a := taskHashFor(t, psqlRequest("-v", "users=10"))
	b := taskHashFor(t, psqlRequest("-v", "users=20"))
	if a == b {
		t.Fatal("different -v values must give different task hashes")
	}
	if a != taskHashFor(t, psqlRequest("-vusers=10")) {
		t.Fatal("the -v spelling must not matter")
	}
	if taskHashFor(t, psqlRequest()) == a {
		t.Fatal("a run with a variable must differ from one without")
	}
}

func TestTaskHashCanonicalSpellingsAndOrder(t *testing.T) {
	base := taskHashFor(t, withDecl(psqlRequest("-v", "seed=42", "-v", "users=1000")))
	spelled := taskHashFor(t, withDecl(psqlRequest("-v", "users=01000", "-v", "seed=042", "-v", "response_probability=0.20")))
	if base != spelled {
		t.Fatal("equivalent spellings and supply order must give the same task hash")
	}
	defaults := taskHashFor(t, withDecl(psqlRequest("-v", "seed=42")))
	if defaults != base {
		t.Fatal("an explicit value equal to the default must equal the default")
	}
}

func TestTaskHashIncludesAllBoundParameters(t *testing.T) {
	base := taskHashFor(t, withDecl(psqlRequest("-v", "seed=42")))
	if taskHashFor(t, withDecl(psqlRequest("-v", "seed=43"))) == base {
		t.Fatal("changing the seed must change the task hash")
	}
	withTimeout := taskHashFor(t, withDecl(psqlRequest("-v", "seed=42", "-v", "statement_timeout=5s")))
	if withTimeout == base {
		t.Fatal("adding a timeout must change the task hash")
	}
	if taskHashFor(t, withDecl(psqlRequest("-v", "seed=42", "-v", "statement_timeout=10min"))) == withTimeout {
		t.Fatal("changing the timeout must change the task hash")
	}
}

func TestInlineTypesAndNativeVariablesShareBinding(t *testing.T) {
	makeRequest := func(value string, args ...string) Request {
		req := psqlRequest(append([]string{"-v", "users=" + value, "-v", "label=Example"}, args...)...)
		req.Params = []params.Spec{{Name: "users", Type: params.TypeInt}}
		req.AllowUndeclaredParams = true
		return req
	}
	first := taskHashFor(t, makeRequest("050"))
	if same := taskHashFor(t, makeRequest("50", "--set=users=050")); same != first {
		t.Fatal("equivalent typed and native values must produce the same hash")
	}
	if changed := taskHashFor(t, makeRequest("100")); changed == first {
		t.Fatal("a changed typed value must produce a different hash")
	}
	mgr := newManager(t, &fakeStore{})
	if _, err := mgr.prepareRequest(makeRequest("050", "-v", "users=100")); err == nil || !strings.Contains(err.Error(), "duplicate_binding") {
		t.Fatalf("expected duplicate_binding, got %v", err)
	}
}

func TestTaskHashFileParameters(t *testing.T) {
	dir := t.TempDir()
	write := func(rel string, content string) string {
		path := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	decl := append(pilotDeclaration(), params.Spec{Name: "seed_file", Type: params.TypeFile})
	hash := func(path string) string {
		req := psqlRequest("-v", "seed=42", "-v", "seed_file="+path)
		req.Params = decl
		return taskHashFor(t, req)
	}
	a := hash(write("one/seed.csv", "a,b\n"))
	if a != hash(write("two/elsewhere.csv", "a,b\n")) {
		t.Fatal("the same content at another path must not change the task hash")
	}
	if a == hash(write("one/seed.csv", "a,b,c\n")) {
		t.Fatal("changed content at the same path must change the task hash")
	}
}

func TestPrepareRequestBindingErrorsBeforeExecution(t *testing.T) {
	mgr := newManager(t, &fakeStore{})
	cases := []struct {
		name string
		req  Request
		want string
	}{
		{"missing required", withDecl(psqlRequest()), "missing_required"},
		{"type mismatch", withDecl(psqlRequest("-v", "seed=abc")), "type_mismatch"},
		{"unknown", withDecl(psqlRequest("-v", "seed=1", "-v", "bogus=1")), "unknown_parameter"},
		{"secret", Request{PrepareKind: "psql", ImageID: "i", PsqlArgs: []string{"-c", "select 1"},
			Params: []params.Spec{{Name: "t", Type: params.TypeString, Secret: true}}}, "secret_unsupported"},
	}
	for _, c := range cases {
		_, err := mgr.prepareRequest(c.req)
		verr, ok := err.(ValidationError)
		if !ok || !strings.Contains(verr.Details, c.want) {
			t.Fatalf("%s: err = %#v, want %s", c.name, err, c.want)
		}
	}
	lb := Request{PrepareKind: "lb", ImageID: "i", LiquibaseArgs: []string{"update"}, Params: pilotDeclaration()}
	if _, err := mgr.prepareRequest(lb); err == nil {
		t.Fatal("parameters must be rejected for liquibase")
	}
}

func TestPrepareRequestKeepsCanonicalVariablesInArgs(t *testing.T) {
	mgr := newManager(t, &fakeStore{})
	prepared, err := mgr.prepareRequest(withDecl(psqlRequest("-v", "seed=042")))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(prepared.argsNormalized, "-v seed=42") || strings.Contains(prepared.argsNormalized, "042") {
		t.Fatalf("script must receive the canonical value: %s", prepared.argsNormalized)
	}
	if prepared.paramsDigest == "" {
		t.Fatal("expected a parameter digest on the prepared request")
	}
}

// Re-running with the same logical parameters reuses the prepared state.
func TestPlanCacheHitForEquivalentParameters(t *testing.T) {
	fake := &fakeStore{statesByID: map[string]store.StateEntry{}}
	mgr := newManager(t, fake)
	ctx := context.Background()

	first := withDecl(psqlRequest("-v", "seed=42"))
	prepared, err := mgr.prepareRequest(first)
	if err != nil {
		t.Fatal(err)
	}
	if errResp := mgr.ensureResolvedImageID(ctx, "job-0", &prepared, nil); errResp != nil {
		t.Fatalf("ensureResolvedImageID: %+v", errResp)
	}
	taskHash, errResp := mgr.computeTaskHash(prepared)
	if errResp != nil {
		t.Fatal(errResp)
	}
	stateID, errResp := mgr.computeOutputStateID("image", prepared.effectiveImageID(), taskHash)
	if errResp != nil {
		t.Fatal(errResp)
	}
	fake.statesByID[stateID] = store.StateEntry{StateID: stateID}

	cached := func(req Request) bool {
		t.Helper()
		req.PlanOnly = true
		// Job ids are fixed in the test manager, so each submit gets a fresh one
		// that shares the same state store.
		run := newManager(t, fake)
		accepted, err := run.Submit(ctx, req)
		if err != nil {
			t.Fatalf("Submit: %v", err)
		}
		status, ok := run.Get(accepted.JobID)
		if !ok || len(status.Tasks) < 3 || status.Tasks[2].Cached == nil {
			t.Fatalf("unexpected status: %+v", status)
		}
		return *status.Tasks[2].Cached
	}
	if !cached(first) {
		t.Fatal("the same parameters must hit the cache")
	}
	if !cached(withDecl(psqlRequest("-v", "seed=042", "-v", "users=01000"))) {
		t.Fatal("equivalent spellings must hit the cache")
	}
	if cached(withDecl(psqlRequest("-v", "seed=42", "-v", "statement_timeout=9s"))) {
		t.Fatal("adding a timeout must miss the cache")
	}
	if cached(withDecl(psqlRequest("-v", "seed=43"))) {
		t.Fatal("changing the seed must miss the cache")
	}
}

func argValue(args []string, name string) (string, bool) {
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "-v" && strings.HasPrefix(args[i+1], name+"=") {
			return strings.TrimPrefix(args[i+1], name+"="), true
		}
	}
	return "", false
}

// End to end through the executor: the script receives canonical values, and a
// second run with equivalent parameters reuses the stored state instead of
// running psql again.
func TestSubmitParameterizedPsqlReusesState(t *testing.T) {
	fake := &fakeStore{}
	first := &fakePsqlRunner{}
	mgr := newManagerWithDeps(t, fake, newQueueStore(t), &testDeps{psql: first})
	req := func(args ...string) Request {
		r := withDecl(Request{PrepareKind: "psql", ImageID: "image-1@sha256:resolved", PsqlArgs: append(args, "-c", "select :users")})
		return r
	}
	if _, err := mgr.Submit(context.Background(), req("-v", "seed=042", "-v", "statement_timeout=5s")); err != nil {
		t.Fatalf("Submit: %v", err)
	}
	if len(first.runs) != 1 {
		t.Fatalf("expected one psql run, got %d", len(first.runs))
	}
	args := first.runs[0].Args
	if v, ok := argValue(args, "seed"); !ok || v != "42" {
		t.Fatalf("script must receive the canonical seed, got %v in %v", v, args)
	}
	if v, ok := argValue(args, "users"); !ok || v != "1000" {
		t.Fatalf("script must receive the default users, got %v in %v", v, args)
	}
	if v, ok := argValue(args, "statement_timeout"); !ok || v != "5s" {
		t.Fatalf("script must receive the timeout, got %v", v)
	}

	again := &fakePsqlRunner{}
	mgr2 := newManagerWithDeps(t, fake, newQueueStore(t), &testDeps{psql: again})
	if _, err := mgr2.Submit(context.Background(), req("-v", "users=01000", "-v", "seed=42", "-v", "statement_timeout=5s")); err != nil {
		t.Fatalf("Submit again: %v", err)
	}
	if len(again.runs) != 0 {
		t.Fatalf("equivalent parameters must reuse the state, psql ran %d time(s)", len(again.runs))
	}

	changed := &fakePsqlRunner{}
	mgr3 := newManagerWithDeps(t, fake, newQueueStore(t), &testDeps{psql: changed})
	if _, err := mgr3.Submit(context.Background(), req("-v", "seed=42", "-v", "statement_timeout=1min")); err != nil {
		t.Fatalf("Submit changed: %v", err)
	}
	if len(changed.runs) != 1 {
		t.Fatalf("a changed timeout must rebuild the state, psql ran %d time(s)", len(changed.runs))
	}
}

func TestSubmitRejectsBindingErrorsBeforeRunning(t *testing.T) {
	psql := &fakePsqlRunner{}
	mgr := newManagerWithDeps(t, &fakeStore{}, newQueueStore(t), &testDeps{psql: psql})
	_, err := mgr.Submit(context.Background(), withDecl(Request{
		PrepareKind: "psql", ImageID: "image-1@sha256:resolved", PsqlArgs: []string{"-c", "select 1"},
	}))
	if err == nil || !strings.Contains(err.Error(), "missing_required") {
		t.Fatalf("expected a binding error, got %v", err)
	}
	if len(psql.runs) != 0 {
		t.Fatal("psql must not run when binding fails")
	}
}

func TestSubmitFileParameterIsMappedToContainerPath(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "load.sql")
	data := filepath.Join(dir, "seed.csv")
	for path, content := range map[string]string{script: "select :'seed_file';", data: "a,b\n"} {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	psql := &fakePsqlRunner{}
	mgr := newManagerWithDeps(t, &fakeStore{}, newQueueStore(t), &testDeps{psql: psql})
	_, err := mgr.Submit(context.Background(), Request{
		PrepareKind: "psql",
		ImageID:     "image-1@sha256:resolved",
		PsqlArgs:    []string{"-v", "seed_file=" + data, "-f", script},
		Params:      []params.Spec{{Name: "seed_file", Type: params.TypeFile}},
	})
	if err != nil {
		t.Fatalf("Submit: %v", err)
	}
	if len(psql.runs) != 1 {
		t.Fatalf("psql runs = %d", len(psql.runs))
	}
	v, ok := argValue(psql.runs[0].Args, "seed_file")
	if !ok || v != containerScriptsRoot+"/seed.csv" {
		t.Fatalf("file parameter must be a container path, got %q in %v", v, psql.runs[0].Args)
	}
}

func TestExecutePsqlStepFileParameterNeedsScriptMount(t *testing.T) {
	mgr := newManagerWithDeps(t, &fakeStore{}, newQueueStore(t), &testDeps{psql: &fakePsqlRunner{}})
	prepared := preparedRequest{
		normalizedArgs: []string{"-v", "seed_file=/host/seed.csv", "-c", "select 1"},
		paramFileVars:  map[string]struct{}{"seed_file": {}},
	}
	if errResp := mgr.executePsqlStep(context.Background(), "job-1", prepared, &jobRuntime{}, taskState{}); errResp == nil {
		t.Fatal("a file parameter without a script mount must fail before psql runs")
	}
}
