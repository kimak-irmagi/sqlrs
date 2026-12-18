package params

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Reference digests were computed by an independent implementation of the
// encoding (a short Python script following the model description), so these
// are cross-checked golden values, not self-referential ones.
const (
	goldenV1 = "c6a993ebd41b0efe5c8eb75ce9df4d8ff1f2dedfb646fb257cb091fc63acd5c0"
	goldenV3 = "4e5631bd964c0b79dd096dd367fdcb27d0028fa1893e610a147792c4eec3c341"
	goldenV5 = "32219729dc55a19771c3a773e5b7d63b786fcf5b2e932fef62e235865b58861d"
	goldenV7 = "0ef7a80520937ca3b5501dd861dc9d96e2850870c10088141d8529d018c964f3"
	goldenV8 = "b6ddb4f808a3025a812063f7c6449387ad7c7274ff075bb74cb58795e59c1dca"
)

func pilotSpecs() []Spec {
	return []Spec{
		{Name: "users", Type: TypeInt},
		{Name: "orders_per_user", Type: TypeInt},
		{Name: "response_probability", Type: TypeDecimal},
		{Name: "seed", Type: TypeInt},
		{Name: "statement_timeout", Type: TypeString, Impact: ImpactExecution},
	}
}

func baseSupplied() []Supplied {
	return sup("users", "1000", "orders_per_user", "10", "response_probability", "0.2", "seed", "42")
}

func digestOf(t *testing.T, specs []Spec, supplied []Supplied, opts BindOptions) string {
	t.Helper()
	return mustBind(t, specs, supplied, opts).Digest()
}

func TestDigestGoldenVectors(t *testing.T) {
	if got := digestOf(t, pilotSpecs(), baseSupplied(), BindOptions{}); got != goldenV1 {
		t.Fatalf("V1 = %s, want %s", got, goldenV1)
	}
	v3 := sup("users", "1000", "orders_per_user", "10", "response_probability", "0.2", "seed", "43")
	if got := digestOf(t, pilotSpecs(), v3, BindOptions{}); got != goldenV3 {
		t.Fatalf("V3 = %s, want %s", got, goldenV3)
	}
}

// P3: different spellings of the same values give the same digest.
func TestDigestSameValuesDifferentSpellings(t *testing.T) {
	spelled := sup("users", "01000", "orders_per_user", "+10", "response_probability", "0.20", "seed", "042")
	if got := digestOf(t, pilotSpecs(), spelled, BindOptions{}); got != goldenV1 {
		t.Fatalf("spelling changed the digest: %s", got)
	}
}

// P4: supply order does not matter.
func TestDigestIgnoresSupplyOrder(t *testing.T) {
	reordered := sup("seed", "42", "response_probability", "0.2", "orders_per_user", "10", "users", "1000")
	if got := digestOf(t, pilotSpecs(), reordered, BindOptions{}); got != goldenV1 {
		t.Fatalf("supply order changed the digest: %s", got)
	}
}

// P5: a state parameter change changes the digest.
func TestDigestStateChangeChangesDigest(t *testing.T) {
	for _, change := range [][2]string{{"users", "1001"}, {"orders_per_user", "11"}, {"response_probability", "0.3"}, {"seed", "43"}} {
		in := baseSupplied()
		for i := range in {
			if in[i].Name == change[0] {
				in[i].Raw = change[1]
			}
		}
		if got := digestOf(t, pilotSpecs(), in, BindOptions{}); got == goldenV1 {
			t.Fatalf("changing %s did not change the digest", change[0])
		}
	}
}

// P6: execution-only parameters never enter the identity.
func TestDigestIgnoresExecutionParameters(t *testing.T) {
	with := append(baseSupplied(), Supplied{Name: "statement_timeout", Raw: "5s"})
	if got := digestOf(t, pilotSpecs(), with, BindOptions{}); got != goldenV1 {
		t.Fatalf("execution parameter changed the digest: %s", got)
	}
	other := append(baseSupplied(), Supplied{Name: "statement_timeout", Raw: "10min"})
	if digestOf(t, pilotSpecs(), other, BindOptions{}) != goldenV1 {
		t.Fatal("a different execution value changed the digest")
	}
}

// P7: file identity is the content digest, not the path.
func TestDigestFileInputs(t *testing.T) {
	root := t.TempDir()
	write := func(rel string, content string) string {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	specs := append(pilotSpecs(), Spec{Name: "seed_file", Type: TypeFile})
	files := BindOptions{Files: DirFiles{Root: root}}
	withFile := func(path string) string {
		return digestOf(t, specs, append(baseSupplied(), Supplied{Name: "seed_file", Raw: path}), files)
	}
	a := withFile(write("a/seed.csv", "a,b\n"))
	if a != goldenV5 {
		t.Fatalf("V5 = %s, want %s", a, goldenV5)
	}
	if a == goldenV1 {
		t.Fatal("adding a file input must change the digest")
	}
	if b := withFile(write("other/place/seed-copy.csv", "a,b\n")); b != a {
		t.Fatal("same content at another path changed the digest")
	}
	if c := withFile(write("c/seed.csv", "a,b,c\n")); c != goldenV7 || c == a {
		t.Fatalf("changed content must change the digest, got %s", c)
	}
	crlf := withFile(write("d/seed.csv", "a,b\r\n"))
	if crlf == a {
		t.Fatal("files are hashed byte-exact: CRLF must differ from LF")
	}
}

// P9: the type tag takes part in the encoding.
func TestDigestTypeTagMatters(t *testing.T) {
	asString := []Spec{
		{Name: "users", Type: TypeString},
		{Name: "orders_per_user", Type: TypeInt},
		{Name: "response_probability", Type: TypeDecimal},
		{Name: "seed", Type: TypeInt},
	}
	if got := digestOf(t, asString, baseSupplied(), BindOptions{}); got != goldenV8 || got == goldenV1 {
		t.Fatalf("V8 = %s", got)
	}
}

// B1: no state parameter, no identity section.
func TestDigestOmittedWithoutStateParameters(t *testing.T) {
	if got := (*Bound)(nil).Digest(); got != "" {
		t.Fatalf("nil Bound digest = %q", got)
	}
	if got := (&Bound{}).Digest(); got != "" {
		t.Fatalf("empty digest = %q", got)
	}
	onlyExec := mustBind(t, pilotSpecs()[4:], sup("statement_timeout", "5s"), BindOptions{})
	if got := onlyExec.Digest(); got != "" {
		t.Fatalf("execution-only run must have no digest, got %q", got)
	}
	if got := mustBind(t, nil, nil, BindOptions{}).Digest(); got != "" {
		t.Fatalf("no parameters must have no digest, got %q", got)
	}
}

func TestDigestExecutionFileIsSkipped(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "x.csv")
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	specs := []Spec{{Name: "f", Type: TypeFile, Impact: ImpactExecution}}
	b := mustBind(t, specs, sup("f", path), BindOptions{Files: DirFiles{Root: root}})
	if b.Digest() != "" {
		t.Fatal("an execution-only file must not enter the identity")
	}
	if len(b.Inputs()) != 1 {
		t.Fatal("it is still an input of the run")
	}
	if (*Bound)(nil).Inputs() != nil {
		t.Fatal("nil Bound has no inputs")
	}
}

func TestDigestSecretsAreNeverHashedInClear(t *testing.T) {
	b := &Bound{Values: []Value{
		{Name: "token", Type: TypeString, Impact: ImpactState, Secret: true, Canonical: "s3cret", Arg: "s3cret"},
	}}
	if b.Digest() != "" {
		t.Fatal("secret values are not part of the digest in this version")
	}
}

func TestManifestRedactsSecretsAndPaths(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "seed.csv")
	if err := os.WriteFile(path, []byte("a,b\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	specs := append(pilotSpecs(), Spec{Name: "seed_file", Type: TypeFile})
	in := append(baseSupplied(), Supplied{Name: "seed_file", Raw: path}, Supplied{Name: "statement_timeout", Raw: "5s"})
	b := mustBind(t, specs, in, BindOptions{Files: DirFiles{Root: root}})
	b.Values = append(b.Values, Value{Name: "token", Type: TypeString, Impact: ImpactExecution, Secret: true, Canonical: "hunter2", Source: SourceCLI})

	m := b.Manifest()
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if strings.Contains(text, "hunter2") {
		t.Fatalf("secret leaked into the manifest: %s", text)
	}
	if strings.Contains(text, root) {
		t.Fatalf("file path leaked into the manifest: %s", text)
	}
	if m.Schema != SchemaTag || m.ParamsDigest != b.Digest() {
		t.Fatalf("manifest header: %+v", m)
	}
	entries := map[string]ManifestEntry{}
	for _, e := range m.Params {
		entries[e.Name] = e
	}
	if e := entries["token"]; e.Value != Redacted || e.InIdentity {
		t.Fatalf("token entry = %+v", e)
	}
	if e := entries["seed_file"]; e.Digest == "" || e.Size != 4 || e.Value != "" || !e.InIdentity {
		t.Fatalf("file entry = %+v", e)
	}
	if e := entries["statement_timeout"]; e.InIdentity || e.Value != "5s" {
		t.Fatalf("execution entry = %+v", e)
	}
	if e := entries["seed"]; !e.InIdentity || e.Value != "42" {
		t.Fatalf("state entry = %+v", e)
	}
	if empty := (*Bound)(nil).Manifest(); empty.Schema != SchemaTag || len(empty.Params) != 0 {
		t.Fatalf("nil manifest = %+v", empty)
	}
}

func TestLookupOnNil(t *testing.T) {
	if _, ok := (*Bound)(nil).Lookup("x"); ok {
		t.Fatal("nil Bound has no values")
	}
}

func TestEditDistance(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{{"", "", 0}, {"abc", "abc", 0}, {"abc", "", 3}, {"", "abc", 3}, {"users", "usres", 2}, {"kitten", "sitting", 3}, {"é", "e", 1}}
	for _, c := range cases {
		if got := editDistance(c.a, c.b); got != c.want {
			t.Fatalf("editDistance(%q,%q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}
