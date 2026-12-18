package params

import (
	"fmt"
	"math/big"
	"regexp"
	"strings"
	"unicode/utf8"
)

// maxDecimalDigits bounds the total number of digits of a decimal literal.
const maxDecimalDigits = 38

var (
	intPattern     = regexp.MustCompile(`^[+-]?[0-9]+$`)
	decimalPattern = regexp.MustCompile(`^([+-]?)([0-9]+)(?:\.([0-9]+))?$`)
)

var boolWords = map[string]string{
	"true": "true", "yes": "true", "on": "true", "1": "true",
	"false": "false", "no": "false", "off": "false", "0": "false",
}

// Canonicalize returns the canonical form of raw for a value-typed spec, or a
// diagnostic when raw is not a valid literal of the type. Canonical forms
// (model section "Canonical representation"):
//
//   - string: bytes unchanged; invalid UTF-8 and NUL are rejected;
//   - int: decimal, no '+', no leading zeros, "-0" -> "0", must fit int64;
//   - decimal: no leading zeros, no trailing fractional zeros, "-0" -> "0",
//     at most 38 digits, no exponent;
//   - bool: "true" or "false";
//   - enum: the declared literal (exact, case-sensitive match).
//
// Canonicalize is deterministic and idempotent. File parameters are not handled
// here (their identity is a content digest, see Bind). The min/max constraints
// of the spec are enforced after canonicalization.
func Canonicalize(spec Spec, raw string) (string, *Diagnostic) {
	canonical, diag := canonicalLiteral(spec, raw)
	if diag != nil {
		diag.Param = spec.Name
		return "", diag
	}
	if diag := checkRange(spec, canonical); diag != nil {
		diag.Param = spec.Name
		return "", diag
	}
	return canonical, nil
}

func canonicalLiteral(spec Spec, raw string) (string, *Diagnostic) {
	switch spec.Type {
	case TypeString:
		if !utf8.ValidString(raw) || strings.ContainsRune(raw, 0) {
			return "", mismatch("string", "valid UTF-8 without NUL")
		}
		return raw, nil
	case TypeInt:
		return canonicalInt(raw)
	case TypeDecimal:
		return canonicalDecimal(raw)
	case TypeBool:
		if v, ok := boolWords[strings.ToLower(raw)]; ok {
			return v, nil
		}
		return "", mismatch("bool", "true/false/yes/no/on/off/1/0")
	case TypeEnum:
		for _, v := range spec.Values {
			if v == raw {
				return v, nil
			}
		}
		return "", &Diagnostic{
			Code:     CodeInvalidEnumValue,
			Message:  fmt.Sprintf("value is not one of %s", strings.Join(spec.Values, ", ")),
			Expected: "one of " + strings.Join(spec.Values, ", "),
		}
	default:
		return "", &Diagnostic{Code: CodeInvalidDeclaration, Message: fmt.Sprintf("type %q has no value canonical form", spec.Type)}
	}
}

func mismatch(typ string, expected string) *Diagnostic {
	return &Diagnostic{
		Code:     CodeTypeMismatch,
		Message:  fmt.Sprintf("expected %s", typ),
		Expected: expected,
	}
}

func canonicalInt(raw string) (string, *Diagnostic) {
	if !intPattern.MatchString(raw) {
		return "", mismatch("int", "[+-]?[0-9]+")
	}
	n, ok := new(big.Int).SetString(strings.TrimPrefix(raw, "+"), 10)
	if !ok || !n.IsInt64() {
		return "", &Diagnostic{Code: CodeOutOfRange, Message: "int does not fit int64", Expected: "int64"}
	}
	return n.String(), nil
}

func canonicalDecimal(raw string) (string, *Diagnostic) {
	m := decimalPattern.FindStringSubmatch(raw)
	if m == nil {
		return "", mismatch("decimal", "[+-]?[0-9]+(.[0-9]+)? without exponent")
	}
	sign, intPart, frac := m[1], m[2], m[3]
	if len(intPart)+len(frac) > maxDecimalDigits {
		return "", &Diagnostic{Code: CodeOutOfRange, Message: "decimal has more than 38 digits", Expected: "at most 38 digits"}
	}
	intPart = strings.TrimLeft(intPart, "0")
	if intPart == "" {
		intPart = "0"
	}
	frac = strings.TrimRight(frac, "0")
	out := intPart
	if frac != "" {
		out += "." + frac
	}
	if out != "0" && sign == "-" {
		out = "-" + out
	}
	return out, nil
}

// checkRange enforces min/max for int and decimal canonical values.
func checkRange(spec Spec, canonical string) *Diagnostic {
	if spec.Type != TypeInt && spec.Type != TypeDecimal {
		return nil
	}
	// canonical is a canonical int/decimal literal, which big.Rat always parses.
	value, _ := new(big.Rat).SetString(canonical)
	if spec.Min != nil {
		if limit, ok := new(big.Rat).SetString(*spec.Min); ok && value.Cmp(limit) < 0 {
			return &Diagnostic{Code: CodeOutOfRange, Message: fmt.Sprintf("value is below the minimum %s", *spec.Min), Expected: ">= " + *spec.Min}
		}
	}
	if spec.Max != nil {
		if limit, ok := new(big.Rat).SetString(*spec.Max); ok && value.Cmp(limit) > 0 {
			return &Diagnostic{Code: CodeOutOfRange, Message: fmt.Sprintf("value is above the maximum %s", *spec.Max), Expected: "<= " + *spec.Max}
		}
	}
	return nil
}
