package params

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func reservedPsql(name string) bool { return name == "AUTOCOMMIT" || name == "ECHO" }

func freelanceSpecs() []Spec {
	return []Spec{
		{Name: "users", Type: TypeInt, Default: str("1000"), Min: str("1")},
		{Name: "orders_per_user", Type: TypeInt, Default: str("10")},
		{Name: "response_probability", Type: TypeDecimal, Default: str("0.2"), Min: str("0"), Max: str("1")},
		{Name: "seed", Type: TypeInt, Required: true},
		{Name: "statement_timeout", Type: TypeString, Impact: ImpactExecution},
	}
}

func sup(pairs ...string) []Supplied {
	var out []Supplied
	for i := 0; i+1 < len(pairs); i += 2 {
		out = append(out, Supplied{Name: pairs[i], Raw: pairs[i+1], Source: SourceCLI})
	}
	return out
}

func mustBind(t *testing.T, specs []Spec, supplied []Supplied, opts BindOptions) *Bound {
	t.Helper()
	b, diags := Bind(specs, supplied, opts)
	if len(diags) != 0 {
		t.Fatalf("Bind: unexpected diagnostics:\n%s", diags)
	}
	return b
}

func codes(d Diagnostics) []Code {
	var out []Code
	for _, item := range d {
		out = append(out, item.Code)
	}
	return out
}

func TestBindAppliesDefaultsAndCanonicalizes(t *testing.T) {
	b := mustBind(t, freelanceSpecs(), sup("seed", "042", "users", "01000"), BindOptions{})
	want := map[string]string{
		"users": "1000", "orders_per_user": "10", "response_probability": "0.2", "seed": "42",
	}
	for name, canonical := range want {
		v, ok := b.Lookup(name)
		if !ok || v.Canonical != canonical || v.Arg != canonical {
			t.Fatalf("%s = %+v (%v), want %s", name, v, ok, canonical)
		}
	}
	if v, _ := b.Lookup("orders_per_user"); v.Source != SourceDefault {
		t.Fatalf("source = %q, want default", v.Source)
	}
	if v, _ := b.Lookup("users"); v.Source != SourceCLI || v.Raw != "01000" {
		t.Fatalf("source/raw = %q/%q", v.Source, v.Raw)
	}
	if _, ok := b.Lookup("statement_timeout"); ok {
		t.Fatal("optional parameter without default must stay unset")
	}
	var names []string
	for _, v := range b.Values {
		names = append(names, v.Name)
	}
	for i := 1; i < len(names); i++ {
		if names[i-1] > names[i] {
			t.Fatalf("values must be sorted by name: %v", names)
		}
	}
}

func TestBindMissingRequiredBeforeAnythingElse(t *testing.T) {
	_, diags := Bind(freelanceSpecs(), sup("users", "5"), BindOptions{})
	if len(diags) != 1 || diags[0].Code != CodeMissingRequired || diags[0].Param != "seed" {
		t.Fatalf("diags = %+v", diags)
	}
}

func TestBindCollectsAllErrorsInOrder(t *testing.T) {
	_, diags := Bind(freelanceSpecs(), sup("users", "1e3", "response_probability", "2", "usres", "5"), BindOptions{})
	got := codes(diags)
	// Reported by parameter name: response_probability, seed, users, usres.
	want := []Code{CodeOutOfRange, CodeMissingRequired, CodeTypeMismatch, CodeUnknownParameter}
	if len(got) != len(want) {
		t.Fatalf("codes = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("codes = %v, want %v", got, want)
		}
	}
	for _, d := range diags {
		if d.Code == CodeUnknownParameter && !strings.Contains(d.Message, `did you mean "users"`) {
			t.Fatalf("expected a hint, got %q", d.Message)
		}
	}
	if diags[2].Got != "1e3" || diags[2].Source != SourceCLI {
		t.Fatalf("diagnostic details: %+v", diags[2])
	}
}

// A rejected value is reported once; it is neither "missing" nor replaced by the default.
func TestBindRejectedValueIsNotAlsoMissing(t *testing.T) {
	specs := []Spec{{Name: "seed", Type: TypeInt, Required: true}, {Name: "users", Type: TypeInt, Default: str("1000")}}
	_, diags := Bind(specs, sup("seed", "abc", "users", "x"), BindOptions{})
	got := codes(diags)
	if len(got) != 2 || got[0] != CodeTypeMismatch || got[1] != CodeTypeMismatch {
		t.Fatalf("codes = %v, want one type_mismatch per parameter", got)
	}
	_, diags = Bind([]Spec{{Name: "f", Type: TypeFile, Required: true}}, sup("f", "/no/such/file"), BindOptions{Files: DirFiles{}})
	if got := codes(diags); len(got) != 1 || got[0] != CodeInputNotFound {
		t.Fatalf("codes = %v, want only input_not_found", got)
	}
}

func TestBindUnknownWithoutHint(t *testing.T) {
	_, diags := Bind([]Spec{{Name: "alpha", Type: TypeString}}, sup("zzzzzzzz", "1"), BindOptions{})
	if len(diags) != 1 || diags[0].Code != CodeUnknownParameter || strings.Contains(diags[0].Message, "did you mean") {
		t.Fatalf("diags = %+v", diags)
	}
}

func TestBindWithoutDeclarationIsImplicitStateString(t *testing.T) {
	b := mustBind(t, nil, sup("x", "01", "y", "hello"), BindOptions{})
	v, _ := b.Lookup("x")
	if v.Type != TypeString || v.Impact != ImpactState || v.Canonical != "01" {
		t.Fatalf("implicit value = %+v", v)
	}
	if b.Digest() == "" {
		t.Fatal("implicit state values must enter the identity")
	}
}

func TestBindReservedNamesAreImplicitStateWhenDeclared(t *testing.T) {
	b := mustBind(t, []Spec{{Name: "n", Type: TypeInt, Default: str("1")}}, sup("AUTOCOMMIT", "off"), BindOptions{Reserved: reservedPsql})
	v, ok := b.Lookup("AUTOCOMMIT")
	if !ok || v.Impact != ImpactState || v.Type != TypeString {
		t.Fatalf("reserved value = %+v", v)
	}
	_, diags := Bind([]Spec{{Name: "ECHO", Type: TypeString}}, nil, BindOptions{Reserved: reservedPsql})
	if len(diags) != 1 || diags[0].Code != CodeInvalidDeclaration {
		t.Fatalf("declaring a reserved name: %+v", diags)
	}
}

func TestBindDuplicates(t *testing.T) {
	specs := []Spec{{Name: "n", Type: TypeInt}}
	if b := mustBind(t, specs, sup("n", "1", "n", "01"), BindOptions{}); len(b.Values) != 1 {
		t.Fatalf("equal canonical duplicates must collapse: %+v", b.Values)
	}
	_, diags := Bind(specs, sup("n", "1", "n", "2"), BindOptions{})
	if len(diags) != 1 || diags[0].Code != CodeDuplicateBinding {
		t.Fatalf("diags = %+v", diags)
	}
	if _, d := Bind(nil, sup("v", "a", "v", "b"), BindOptions{}); len(d) != 1 || d[0].Code != CodeDuplicateBinding {
		t.Fatalf("implicit duplicates: %+v", d)
	}
}

func TestBindEmptySourceDefaultsToCLI(t *testing.T) {
	b := mustBind(t, []Spec{{Name: "n", Type: TypeInt}}, []Supplied{{Name: "n", Raw: "5"}}, BindOptions{})
	if v, _ := b.Lookup("n"); v.Source != SourceCLI {
		t.Fatalf("source = %q, want cli", v.Source)
	}
}

func TestBindDefaultFailureIsReported(t *testing.T) {
	// A declaration that validates but whose default is invalid cannot reach Bind;
	// the declaration check rejects it first.
	_, diags := Bind([]Spec{{Name: "n", Type: TypeInt, Default: str("abc")}}, nil, BindOptions{})
	if len(diags) != 1 || diags[0].Code != CodeInvalidDeclaration {
		t.Fatalf("diags = %+v", diags)
	}
}

func TestBindFileParameters(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "seed.csv")
	if err := os.WriteFile(path, []byte("a,b\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	specs := []Spec{{Name: "seed_file", Type: TypeFile}}
	b := mustBind(t, specs, sup("seed_file", path), BindOptions{Files: DirFiles{Root: root}})
	v, _ := b.Lookup("seed_file")
	if !strings.HasPrefix(v.Canonical, FilePrefix) || v.Arg != path || v.Input == nil || v.Input.Size != 4 {
		t.Fatalf("file value = %+v", v)
	}
	if inputs := b.Inputs(); len(inputs) != 1 || inputs[0].Name != "seed_file" {
		t.Fatalf("inputs = %+v", inputs)
	}

	_, diags := Bind(specs, sup("seed_file", path), BindOptions{})
	if len(diags) != 1 || diags[0].Code != CodeInputNotFound {
		t.Fatalf("no resolver: %+v", diags)
	}
	_, diags = Bind(specs, sup("seed_file", filepath.Join(root, "missing.csv")), BindOptions{Files: DirFiles{Root: root}})
	if len(diags) != 1 || diags[0].Code != CodeInputNotFound || diags[0].Source != SourceCLI {
		t.Fatalf("missing file: %+v", diags)
	}
}

func TestDirFilesErrors(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	outFile := filepath.Join(outside, "x.csv")
	if err := os.WriteFile(outFile, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	inside := filepath.Join(root, "in.csv")
	if err := os.WriteFile(inside, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link.csv")
	if err := os.Symlink(outFile, link); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "sub")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	files := DirFiles{Root: root}
	cases := []struct {
		path string
		code Code
	}{
		{"relative.csv", CodeInputNotFound},
		{filepath.Join(root, "nope.csv"), CodeInputNotFound},
		{outFile, CodeInputOutsideWorkspace},
		{link, CodeInputOutsideWorkspace},
		{dir, CodeInputNotFound},
	}
	for _, c := range cases {
		if _, diag := files.Resolve("f", c.path); diag == nil || diag.Code != c.code {
			t.Fatalf("Resolve(%s) = %v, want %s", c.path, diag, c.code)
		}
	}
	if in, diag := files.Resolve("f", inside); diag != nil || in.Size != 1 {
		t.Fatalf("Resolve(inside) = %+v, %v", in, diag)
	}
	if _, diag := (DirFiles{}).Resolve("f", outFile); diag != nil {
		t.Fatalf("no root means no workspace check: %v", diag)
	}
	if _, diag := (DirFiles{Root: filepath.Join(root, "gone")}).Resolve("f", inside); diag == nil {
		t.Fatal("a file outside a missing root must be rejected")
	}
}

func TestBindUnreadableFile(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("permissions are not enforced for root")
	}
	root := t.TempDir()
	path := filepath.Join(root, "secret.csv")
	if err := os.WriteFile(path, []byte("x"), 0o000); err != nil {
		t.Fatal(err)
	}
	if _, diag := (DirFiles{Root: root}).Resolve("f", path); diag == nil || diag.Code != CodeInputNotFound {
		t.Fatalf("unreadable file: %v", diag)
	}
}
