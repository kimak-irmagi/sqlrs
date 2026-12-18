package params

import (
	"strings"
	"testing"
)

func str(s string) *string { return &s }

func TestCanonicalizeValid(t *testing.T) {
	enum := Spec{Name: "region", Type: TypeEnum, Values: []string{"eu", "us"}}
	cases := []struct {
		spec Spec
		raw  string
		want string
	}{
		{Spec{Type: TypeString}, "  a b  ", "  a b  "},
		{Spec{Type: TypeString}, "é", "é"},
		{Spec{Type: TypeString}, "", ""},
		{Spec{Type: TypeInt}, "1000", "1000"},
		{Spec{Type: TypeInt}, "01000", "1000"},
		{Spec{Type: TypeInt}, "+10", "10"},
		{Spec{Type: TypeInt}, "-0", "0"},
		{Spec{Type: TypeInt}, "-007", "-7"},
		{Spec{Type: TypeInt}, "9223372036854775807", "9223372036854775807"},
		{Spec{Type: TypeDecimal}, "0.2", "0.2"},
		{Spec{Type: TypeDecimal}, "0.20", "0.2"},
		{Spec{Type: TypeDecimal}, "007.500", "7.5"},
		{Spec{Type: TypeDecimal}, "1.0", "1"},
		{Spec{Type: TypeDecimal}, "-0.0", "0"},
		{Spec{Type: TypeDecimal}, "-0.50", "-0.5"},
		{Spec{Type: TypeDecimal}, "000", "0"},
		{Spec{Type: TypeBool}, "TRUE", "true"},
		{Spec{Type: TypeBool}, "yes", "true"},
		{Spec{Type: TypeBool}, "On", "true"},
		{Spec{Type: TypeBool}, "1", "true"},
		{Spec{Type: TypeBool}, "False", "false"},
		{Spec{Type: TypeBool}, "no", "false"},
		{Spec{Type: TypeBool}, "off", "false"},
		{Spec{Type: TypeBool}, "0", "false"},
		{enum, "eu", "eu"},
	}
	for _, c := range cases {
		got, diag := Canonicalize(c.spec, c.raw)
		if diag != nil {
			t.Fatalf("Canonicalize(%s, %q): unexpected %v", c.spec.Type, c.raw, diag)
		}
		if got != c.want {
			t.Fatalf("Canonicalize(%s, %q) = %q, want %q", c.spec.Type, c.raw, got, c.want)
		}
	}
}

func TestCanonicalizeInvalid(t *testing.T) {
	enum := Spec{Name: "region", Type: TypeEnum, Values: []string{"eu", "us"}}
	cases := []struct {
		spec Spec
		raw  string
		code Code
	}{
		{Spec{Name: "s", Type: TypeString}, "a\x00b", CodeTypeMismatch},
		{Spec{Name: "s", Type: TypeString}, "\xff\xfe", CodeTypeMismatch},
		{Spec{Name: "n", Type: TypeInt}, "1e3", CodeTypeMismatch},
		{Spec{Name: "n", Type: TypeInt}, "1_000", CodeTypeMismatch},
		{Spec{Name: "n", Type: TypeInt}, " 1", CodeTypeMismatch},
		{Spec{Name: "n", Type: TypeInt}, "0x10", CodeTypeMismatch},
		{Spec{Name: "n", Type: TypeInt}, "", CodeTypeMismatch},
		{Spec{Name: "n", Type: TypeInt}, "9223372036854775808", CodeOutOfRange},
		{Spec{Name: "d", Type: TypeDecimal}, "2e-1", CodeTypeMismatch},
		{Spec{Name: "d", Type: TypeDecimal}, ".5", CodeTypeMismatch},
		{Spec{Name: "d", Type: TypeDecimal}, "NaN", CodeTypeMismatch},
		{Spec{Name: "d", Type: TypeDecimal}, strings.Repeat("9", 39), CodeOutOfRange},
		{Spec{Name: "b", Type: TypeBool}, "maybe", CodeTypeMismatch},
		{enum, "EU", CodeInvalidEnumValue},
		{enum, "", CodeInvalidEnumValue},
		{Spec{Name: "f", Type: TypeFile}, "x", CodeInvalidDeclaration},
	}
	for _, c := range cases {
		_, diag := Canonicalize(c.spec, c.raw)
		if diag == nil {
			t.Fatalf("Canonicalize(%s, %q): expected %s", c.spec.Type, c.raw, c.code)
		}
		if diag.Code != c.code {
			t.Fatalf("Canonicalize(%s, %q) code = %s, want %s", c.spec.Type, c.raw, diag.Code, c.code)
		}
		if diag.Param != c.spec.Name {
			t.Fatalf("diagnostic param = %q, want %q", diag.Param, c.spec.Name)
		}
	}
	if len(strings.Repeat("9", 38)) != 38 {
		t.Fatal("test constant")
	}
	if _, diag := Canonicalize(Spec{Name: "d", Type: TypeDecimal}, strings.Repeat("9", 38)); diag != nil {
		t.Fatalf("38 digits must be accepted: %v", diag)
	}
}

func TestCanonicalizeRange(t *testing.T) {
	spec := Spec{Name: "n", Type: TypeInt, Min: str("1"), Max: str("100")}
	for _, raw := range []string{"1", "100", "050"} {
		if _, diag := Canonicalize(spec, raw); diag != nil {
			t.Fatalf("%q must be in range: %v", raw, diag)
		}
	}
	for _, raw := range []string{"0", "101", "-5"} {
		_, diag := Canonicalize(spec, raw)
		if diag == nil || diag.Code != CodeOutOfRange {
			t.Fatalf("%q must be out of range, got %v", raw, diag)
		}
	}
	dec := Spec{Name: "p", Type: TypeDecimal, Min: str("0"), Max: str("1")}
	if _, diag := Canonicalize(dec, "0.20"); diag != nil {
		t.Fatalf("0.20 in [0,1]: %v", diag)
	}
	for _, raw := range []string{"1.01", "-0.1"} {
		if _, diag := Canonicalize(dec, raw); diag == nil || diag.Code != CodeOutOfRange {
			t.Fatalf("%q must be out of range, got %v", raw, diag)
		}
	}
	if _, diag := Canonicalize(Spec{Name: "s", Type: TypeString, Min: str("5")}, "abc"); diag != nil {
		t.Fatalf("range must not apply to strings: %v", diag)
	}
}

// P2: canonicalization is idempotent. P1: it is deterministic.
func TestCanonicalizeIdempotent(t *testing.T) {
	cases := []struct {
		spec Spec
		raw  string
	}{
		{Spec{Type: TypeInt}, "-007"},
		{Spec{Type: TypeInt}, "+0"},
		{Spec{Type: TypeDecimal}, "007.500"},
		{Spec{Type: TypeDecimal}, "-0.0"},
		{Spec{Type: TypeBool}, "YES"},
		{Spec{Type: TypeString}, " x "},
	}
	for _, c := range cases {
		once, diag := Canonicalize(c.spec, c.raw)
		if diag != nil {
			t.Fatal(diag)
		}
		again, diag := Canonicalize(c.spec, once)
		if diag != nil || again != once {
			t.Fatalf("not idempotent for %s %q: %q then %q (%v)", c.spec.Type, c.raw, once, again, diag)
		}
		repeat, _ := Canonicalize(c.spec, c.raw)
		if repeat != once {
			t.Fatalf("not deterministic for %s %q", c.spec.Type, c.raw)
		}
	}
}

func TestDiagnosticsFormatAndOrder(t *testing.T) {
	d := Diagnostics{
		{Code: CodeTypeMismatch, Param: "b", Message: "m2"},
		{Code: CodeMissingRequired, Param: "a", Message: "m1"},
		{Code: CodeInvalidEnumValue, Param: "b", Message: "m3"},
		{Code: CodeInvalidEnumValue, Param: "b", Message: "m0"},
	}
	sorted := d.sorted()
	order := []string{"a", "b", "b", "b"}
	for i, p := range order {
		if sorted[i].Param != p {
			t.Fatalf("order[%d] = %s, want %s", i, sorted[i].Param, p)
		}
	}
	if sorted[1].Code != CodeInvalidEnumValue || sorted[1].Message != "m0" || sorted[3].Code != CodeTypeMismatch {
		t.Fatalf("unexpected order: %+v", sorted)
	}
	want := `error[type_mismatch]: parameter "users": expected int`
	if got := (Diagnostic{Code: CodeTypeMismatch, Param: "users", Message: "expected int"}).Error(); got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
	if !strings.Contains(d.Error(), "\n") {
		t.Fatalf("Diagnostics.Error must join lines: %q", d.Error())
	}
	var asErr error = d
	if asErr == nil {
		t.Fatal("Diagnostics must implement error")
	}
}
