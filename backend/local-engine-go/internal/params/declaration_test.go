package params

import "testing"

func TestValidateSpecsAcceptsFreelanceDeclaration(t *testing.T) {
	specs := append(freelanceSpecs(),
		Spec{Name: "region", Type: TypeEnum, Values: []string{"eu", "us"}, Default: str("eu")},
		Spec{Name: "verbose", Type: TypeBool, Default: str("no")},
		Spec{Name: "seed_file", Type: TypeFile},
	)
	if diags := ValidateSpecs(specs, DeclarationOptions{Reserved: reservedPsql}); len(diags) != 0 {
		t.Fatalf("unexpected diagnostics:\n%s", diags)
	}
}

func TestValidateSpecsRejects(t *testing.T) {
	cases := []struct {
		name  string
		specs []Spec
		code  Code
	}{
		{"bad name", []Spec{{Name: "1x", Type: TypeInt}}, CodeInvalidDeclaration},
		{"empty name", []Spec{{Name: "", Type: TypeInt}}, CodeInvalidDeclaration},
		{"dash in name", []Spec{{Name: "a-b", Type: TypeInt}}, CodeInvalidDeclaration},
		{"duplicate", []Spec{{Name: "a", Type: TypeInt}, {Name: "a", Type: TypeInt}}, CodeInvalidDeclaration},
		{"reserved", []Spec{{Name: "ECHO", Type: TypeString}}, CodeInvalidDeclaration},
		{"unknown type", []Spec{{Name: "a", Type: "float"}}, CodeInvalidDeclaration},
		{"bad impact", []Spec{{Name: "a", Type: TypeInt, Impact: "maybe"}}, CodeInvalidDeclaration},
		{"required and default", []Spec{{Name: "a", Type: TypeInt, Required: true, Default: str("1")}}, CodeInvalidDeclaration},
		{"default of wrong type", []Spec{{Name: "a", Type: TypeInt, Default: str("x")}}, CodeInvalidDeclaration},
		{"default out of range", []Spec{{Name: "a", Type: TypeInt, Default: str("0"), Min: str("1")}}, CodeInvalidDeclaration},
		{"default on file", []Spec{{Name: "a", Type: TypeFile, Default: str("x")}}, CodeInvalidDeclaration},
		{"enum without values", []Spec{{Name: "a", Type: TypeEnum}}, CodeInvalidDeclaration},
		{"enum duplicate value", []Spec{{Name: "a", Type: TypeEnum, Values: []string{"x", "x"}}}, CodeInvalidDeclaration},
		{"values on non-enum", []Spec{{Name: "a", Type: TypeInt, Values: []string{"1"}}}, CodeInvalidDeclaration},
		{"min on string", []Spec{{Name: "a", Type: TypeString, Min: str("1")}}, CodeInvalidDeclaration},
		{"max on bool", []Spec{{Name: "a", Type: TypeBool, Max: str("1")}}, CodeInvalidDeclaration},
		{"min above max", []Spec{{Name: "a", Type: TypeInt, Min: str("5"), Max: str("1")}}, CodeInvalidDeclaration},
		{"bad min literal", []Spec{{Name: "a", Type: TypeInt, Min: str("x")}}, CodeInvalidDeclaration},
		{"bad max literal", []Spec{{Name: "a", Type: TypeDecimal, Max: str("1e3")}}, CodeInvalidDeclaration},
		{"secret unsupported", []Spec{{Name: "a", Type: TypeString, Secret: true}}, CodeSecretUnsupported},
	}
	for _, c := range cases {
		diags := ValidateSpecs(c.specs, DeclarationOptions{Reserved: reservedPsql})
		if len(diags) == 0 {
			t.Fatalf("%s: expected a diagnostic", c.name)
		}
		found := false
		for _, d := range diags {
			if d.Code == c.code {
				found = true
			}
		}
		if !found {
			t.Fatalf("%s: codes = %v, want %s", c.name, codes(diags), c.code)
		}
	}
}

func TestValidateSpecsSecretWithDefault(t *testing.T) {
	diags := ValidateSpecs([]Spec{{Name: "a", Type: TypeString, Secret: true, Default: str("x")}}, DeclarationOptions{})
	got := codes(diags)
	if len(got) != 2 {
		t.Fatalf("codes = %v, want invalid_declaration and secret_unsupported", got)
	}
}

func TestNormalizeSpecDefaultsToState(t *testing.T) {
	if got := NormalizeSpec(Spec{Name: "a", Type: TypeInt}).Impact; got != ImpactState {
		t.Fatalf("default impact = %q, want state (fail-closed)", got)
	}
	if got := NormalizeSpec(Spec{Name: "a", Type: TypeInt, Impact: ImpactExecution}).Impact; got != ImpactExecution {
		t.Fatalf("explicit impact lost: %q", got)
	}
}
