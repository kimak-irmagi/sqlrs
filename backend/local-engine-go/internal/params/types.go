// Package params implements the parameterized-prepare model: declarations,
// binding, canonical values, external file inputs and the parameter section of
// the state identity.
//
// The package is independent of any prepare kind (psql, liquibase, ...). A prepare
// kind adapter extracts raw name/value pairs, calls Bind and then feeds the
// canonical values back to its tool. The normative description is the
// parameterized prepare model ("Параметризованная подготовка состояния БД":
// declaration and binding diagnostics, canonical forms, identity rules,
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

// Spec declares one parameter. Default, Min and Max hold literals in the same
// textual form as run-time values; they are validated and canonicalized by the
// declaration rules.
type Spec struct {
	Name     string   `json:"name"`
	Type     Type     `json:"type"`
	Required bool     `json:"required,omitempty"`
	Default  *string  `json:"default,omitempty"`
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

// SourceCLI identifies a parameter supplied through the command line.
const SourceCLI = "cli"

// A bound value comes from an invocation argument or the parameter declaration.
const (
	SourceArgument = "argument"
	SourceDefault  = "default"
)

// Input is an external file input: its content digest, not its path, takes part
// in the identity.
type Input struct {
	Path   string
	Digest string
}

// Value is one bound parameter after canonicalization.
type Value struct {
	Name   string
	Type   Type
	Source string
	// Canonical is the canonical form used for identity. For files it is the
	// content digest "sha256:<hex>".
	Canonical string
	// Arg is the value handed to the script: the canonical value, or the file
	// path for file parameters (invariant I1 of the model).
	Arg string
}

// Bound is the result of binding: the typed values of one run sorted by name.
type Bound struct {
	Values []Value
}
