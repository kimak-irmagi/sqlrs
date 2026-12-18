package params

import (
	"fmt"
	"math/big"
	"regexp"
)

var namePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// DeclarationOptions tunes declaration validation for a prepare kind.
type DeclarationOptions struct {
	// Reserved reports names a prepare kind owns (for psql: its special
	// variables). Declaring such a name is an invalid declaration.
	Reserved func(name string) bool
}

// NormalizeSpec fills the defaults of a declaration: the role defaults to
// ImpactState (fail-closed rule C1).
func NormalizeSpec(spec Spec) Spec {
	if spec.Impact == "" {
		spec.Impact = ImpactState
	}
	return spec
}

// ValidateSpecs checks a declaration list against the declaration rules of the
// model: name syntax and uniqueness, known type and role, enum values,
// required/default exclusivity, constraint consistency and default validity.
// It returns all problems in deterministic order.
func ValidateSpecs(specs []Spec, opts DeclarationOptions) Diagnostics {
	var out Diagnostics
	seen := map[string]bool{}
	for _, raw := range specs {
		spec := NormalizeSpec(raw)
		bad := func(format string, args ...any) {
			out = append(out, Diagnostic{Code: CodeInvalidDeclaration, Param: spec.Name, Message: fmt.Sprintf(format, args...)})
		}
		if !namePattern.MatchString(spec.Name) {
			bad("name must match [A-Za-z_][A-Za-z0-9_]*")
			continue
		}
		if seen[spec.Name] {
			bad("parameter is declared more than once")
			continue
		}
		seen[spec.Name] = true
		if opts.Reserved != nil && opts.Reserved(spec.Name) {
			bad("name is reserved by the prepare tool")
		}
		out = append(out, validateSpec(spec)...)
	}
	return out.sorted()
}

func validateSpec(spec Spec) Diagnostics {
	var out Diagnostics
	bad := func(format string, args ...any) {
		out = append(out, Diagnostic{Code: CodeInvalidDeclaration, Param: spec.Name, Message: fmt.Sprintf(format, args...)})
	}
	switch spec.Type {
	case TypeString, TypeInt, TypeBool, TypeEnum, TypeDecimal, TypeFile:
	default:
		bad("unknown type %q", spec.Type)
		return out
	}
	if spec.Impact != ImpactState && spec.Impact != ImpactExecution {
		bad("impact must be %q or %q", ImpactState, ImpactExecution)
	}
	if spec.Secret {
		out = append(out, Diagnostic{Code: CodeSecretUnsupported, Param: spec.Name, Message: "secret parameters are not supported in this version"})
	}
	if spec.Required && spec.Default != nil {
		bad("required and default are mutually exclusive")
	}
	if spec.Default != nil && (spec.Secret || spec.Type == TypeFile) {
		bad("default is not allowed for secret and file parameters")
	}
	if spec.Type == TypeEnum {
		if len(spec.Values) == 0 {
			bad("enum requires a non-empty values list")
		}
		seenValue := map[string]bool{}
		for _, v := range spec.Values {
			if seenValue[v] {
				bad("enum value %q is listed twice", v)
			}
			seenValue[v] = true
		}
	} else if len(spec.Values) != 0 {
		bad("values are only allowed for enum")
	}
	numeric := spec.Type == TypeInt || spec.Type == TypeDecimal
	if !numeric && (spec.Min != nil || spec.Max != nil) {
		bad("min and max are only allowed for int and decimal")
	}
	if numeric {
		out = append(out, validateLimits(spec)...)
	}
	if spec.Default != nil && spec.Type != TypeFile && !spec.Secret {
		if _, diag := Canonicalize(spec, *spec.Default); diag != nil {
			bad("default %q is invalid: %s", *spec.Default, diag.Message)
		}
	}
	return out
}

func validateLimits(spec Spec) Diagnostics {
	var out Diagnostics
	bad := func(format string, args ...any) {
		out = append(out, Diagnostic{Code: CodeInvalidDeclaration, Param: spec.Name, Message: fmt.Sprintf(format, args...)})
	}
	var lo, hi *big.Rat
	for _, limit := range []struct {
		name  string
		value *string
		into  **big.Rat
	}{{"min", spec.Min, &lo}, {"max", spec.Max, &hi}} {
		if limit.value == nil {
			continue
		}
		canonical, diag := canonicalLiteral(Spec{Name: spec.Name, Type: spec.Type}, *limit.value)
		if diag != nil {
			bad("%s %q is not a valid %s", limit.name, *limit.value, spec.Type)
			continue
		}
		r, _ := new(big.Rat).SetString(canonical)
		*limit.into = r
	}
	if lo != nil && hi != nil && lo.Cmp(hi) > 0 {
		bad("min must not exceed max")
	}
	return out
}
