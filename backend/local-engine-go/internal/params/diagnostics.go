package params

import (
	"fmt"
	"sort"
	"strings"
)

// Code is a stable machine-readable diagnostic code.
type Code string

// Diagnostic codes (model: "Declaration and binding diagnostics").
const (
	CodeInvalidDeclaration    Code = "invalid_declaration"
	CodeUnknownParameter      Code = "unknown_parameter"
	CodeMissingRequired       Code = "missing_required"
	CodeTypeMismatch          Code = "type_mismatch"
	CodeOutOfRange            Code = "out_of_range"
	CodeInvalidEnumValue      Code = "invalid_enum_value"
	CodeDuplicateBinding      Code = "duplicate_binding"
	CodeInputNotFound         Code = "input_not_found"
	CodeInputOutsideWorkspace Code = "input_outside_workspace"
	CodeSecretUnsupported     Code = "secret_unsupported"
)

// Redacted replaces secret values in diagnostics and manifests.
const Redacted = "***"

// Diagnostic describes one declaration or binding problem. It never carries a
// secret in clear text: callers pass Redacted as Got for secret parameters.
type Diagnostic struct {
	Code     Code   `json:"code"`
	Param    string `json:"param"`
	Message  string `json:"message"`
	Expected string `json:"expected,omitempty"`
	Got      string `json:"got,omitempty"`
	Source   string `json:"source,omitempty"`
}

func (d Diagnostic) Error() string {
	text := fmt.Sprintf("error[%s]: parameter %q: %s", d.Code, d.Param, d.Message)
	return text
}

// Diagnostics is a list of problems; it implements error so that a non-empty
// list can be returned as one error. Binding collects all problems instead of
// stopping at the first one.
type Diagnostics []Diagnostic

func (d Diagnostics) Error() string {
	lines := make([]string, 0, len(d))
	for _, item := range d {
		lines = append(lines, item.Error())
	}
	return strings.Join(lines, "\n")
}

// sorted returns the diagnostics in the deterministic reporting order: by
// parameter name, then by code, then by message.
func (d Diagnostics) sorted() Diagnostics {
	out := append(Diagnostics{}, d...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Param != out[j].Param {
			return out[i].Param < out[j].Param
		}
		if out[i].Code != out[j].Code {
			return out[i].Code < out[j].Code
		}
		return out[i].Message < out[j].Message
	})
	return out
}
