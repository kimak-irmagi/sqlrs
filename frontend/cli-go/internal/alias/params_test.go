package alias

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeAlias(t *testing.T, name string, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadPrepareAliasParsesParamsSortedByName(t *testing.T) {
	path := writeAlias(t, "x.prep.s9s.yaml", `kind: psql
args: [-f, gen.sql]
params:
  users: {type: int, default: 1000, min: 1}
  region: {type: Enum, values: [eu, us], default: eu}
  p: {type: decimal, default: 0.20, min: 0, max: 1}
  seed: {type: int, required: true}
  timeout: {type: string, impact: Execution}
  token: {type: string, secret: true}
`)
	def, err := loadPrepareAlias(path)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, p := range def.Params {
		names = append(names, p.Name)
	}
	if !reflect.DeepEqual(names, []string{"p", "region", "seed", "timeout", "token", "users"}) {
		t.Fatalf("names = %v", names)
	}
	byName := map[string]Param{}
	for _, p := range def.Params {
		byName[p.Name] = p
	}
	if d := byName["p"]; *d.Default != "0.20" || *d.Min != "0" || *d.Max != "1" || d.Type != "decimal" {
		t.Fatalf("decimal literal must survive as text: %+v", d)
	}
	if r := byName["region"]; r.Type != "enum" || !reflect.DeepEqual(r.Values, []string{"eu", "us"}) || *r.Default != "eu" {
		t.Fatalf("enum: %+v", r)
	}
	if s := byName["seed"]; !s.Required || s.Default != nil {
		t.Fatalf("seed: %+v", s)
	}
	if byName["timeout"].Impact != "execution" || !byName["token"].Secret || *byName["users"].Min != "1" {
		t.Fatalf("flags: %+v", byName)
	}
}

func TestLoadPrepareAliasWithoutParams(t *testing.T) {
	def, err := loadPrepareAlias(writeAlias(t, "x.prep.s9s.yaml", "kind: psql\nargs: [-c, select 1]\n"))
	if err != nil || def.Params != nil {
		t.Fatalf("def = %+v, err = %v", def, err)
	}
}

func TestLoadPrepareAliasRejectsParamsForLiquibase(t *testing.T) {
	path := writeAlias(t, "x.prep.s9s.yaml", "kind: lb\nargs: [update]\nparams:\n  a: {type: string}\n")
	if _, err := loadPrepareAlias(path); err == nil || !strings.Contains(err.Error(), "params are only supported for psql") {
		t.Fatalf("err = %v", err)
	}
}

func TestLoadRunAliasRejectsParams(t *testing.T) {
	path := writeAlias(t, "x.run.s9s.yaml", "kind: psql\nargs: [-c, select 1]\nparams:\n  a: {type: string}\n")
	if _, err := loadRunAlias(path); err == nil || !strings.Contains(err.Error(), "run alias does not support params") {
		t.Fatalf("err = %v", err)
	}
}

func TestScalarTextIgnoresNonScalars(t *testing.T) {
	path := writeAlias(t, "x.prep.s9s.yaml", "kind: psql\nargs: [-c, select 1]\nparams:\n  a: {type: int, default: [1, 2]}\n")
	def, err := loadPrepareAlias(path)
	if err != nil || def.Params[0].Default != nil {
		t.Fatalf("def = %+v, err = %v", def, err)
	}
}
