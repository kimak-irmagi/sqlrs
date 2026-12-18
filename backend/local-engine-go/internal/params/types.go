// Package params implements the parameterized-prepare model: declarations,
// binding, canonical values, external file inputs and the parameter section of
// the state identity.
//
// The package is independent of any prepare kind (psql, liquibase, ...). A prepare
// kind adapter extracts raw name/value pairs, calls Bind and then feeds the
// canonical values back to its tool. The normative description is the
// parameterized prepare model ("Параметризованная подготовка состояния БД":
// roles, declaration and binding diagnostics, canonical forms, identity rules,
// equivalence criteria), kept in the thesis docs folder docs/sem7-params.
package params

// Type is the type of a declared parameter.
type Type string

// Supported parameter types.
const (
	TypeString  Type = "string"
	TypeInt     Type = "int"
	TypeBool    Type = "bool"
	TypeEnum    Type = "enum"
	TypeDecimal Type = "decimal"
	TypeFile    Type = "file"
)

// Impact is the role of a parameter with respect to the logical database state.
type Impact string

// Parameter roles. ImpactState is the fail-closed default.
const (
	// ImpactState parameters take part in the state identity.
	ImpactState Impact = "state"
	// ImpactExecution parameters affect only how the script is executed and never
	// enter the identity.
	ImpactExecution Impact = "execution"
)

// Spec declares one parameter. Default, Min and Max hold literals in the same
// textual form as run-time values; they are validated and canonicalized by the
// declaration rules.
type Spec struct {
	Name     string   `json:"name"`
	Type     Type     `json:"type"`
	Required bool     `json:"required,omitempty"`
	Default  *string  `json:"default,omitempty"`
	Impact   Impact   `json:"impact,omitempty"`
	Secret   bool     `json:"secret,omitempty"`
	Values   []string `json:"values,omitempty"`
	Min      *string  `json:"min,omitempty"`
	Max      *string  `json:"max,omitempty"`
}

// Supplied is one raw value provided for a run, for example by `psql -v`.
type Supplied struct {
	Name   string
	Raw    string
	Source string
}

// Source names for Supplied.Source and Value.Source.
const (
	SourceCLI     = "cli"
	SourceDefault = "default"
)

// Input is an external file input: its content digest, not its path, takes part
// in the identity.
type Input struct {
	Name   string `json:"name"`
	Path   string `json:"-"`
	Digest string `json:"digest"`
	Size   int64  `json:"size"`
}

// Value is one bound parameter after canonicalization.
type Value struct {
	Name   string
	Type   Type
	Impact Impact
	Secret bool
	// Raw is the text the user supplied (empty for defaults).
	Raw string
	// Canonical is the canonical form used for identity. For files it is the
	// content digest "sha256:<hex>".
	Canonical string
	// Arg is the value handed to the script: the canonical value, or the file
	// path for file parameters (invariant I1 of the model).
	Arg    string
	Source string
	Input  *Input
}

// Bound is the result of binding: the typed values of one run sorted by name.
type Bound struct {
	Values []Value
}

// Lookup returns the bound value with the given name.
func (b *Bound) Lookup(name string) (Value, bool) {
	if b == nil {
		return Value{}, false
	}
	for _, v := range b.Values {
		if v.Name == name {
			return v, true
		}
	}
	return Value{}, false
}
