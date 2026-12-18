package params

import (
	"fmt"
	"sort"
)

// BindOptions configures Bind.
type BindOptions struct {
	// Files resolves file parameters. It is required when a declaration contains
	// file parameters that receive a value.
	Files FileResolver
	// Reserved reports names owned by the prepare kind (psql special variables).
	// Such names are never declared; when supplied they are accepted as implicit
	// string parameters with the state role.
	Reserved func(name string) bool
}

// Bind turns a declaration and the supplied raw values into a Bound set, or
// returns diagnostics. It is a pure function of its inputs (plus the file
// contents behind file parameters) and runs before any DBMS or container is
// started. All problems are collected and returned in deterministic order.
//
// Rules (model, "Declaration model and binding diagnostics"):
//   - without a declaration every supplied name is an implicit string parameter
//     with the state role (compatibility rule B2);
//   - with a declaration a supplied name that is neither declared nor reserved is
//     an unknown_parameter error;
//   - a declared parameter without a value takes its default, or fails with
//     missing_required when it is required, or stays unset;
//   - the same name supplied twice with different canonical values is a
//     duplicate_binding error.
func Bind(specs []Spec, supplied []Supplied, opts BindOptions) (*Bound, Diagnostics) {
	if diags := ValidateSpecs(specs, DeclarationOptions{Reserved: opts.Reserved}); len(diags) > 0 {
		return nil, diags
	}
	declared := make(map[string]Spec, len(specs))
	for _, s := range specs {
		declared[s.Name] = NormalizeSpec(s)
	}

	var diags Diagnostics
	values := map[string]Value{}
	// failed names a declared parameter whose supplied value was rejected: it must
	// not additionally be reported as missing or silently replaced by its default.
	failed := map[string]bool{}
	for _, item := range supplied {
		spec, isDeclared := declared[item.Name]
		if !isDeclared {
			switch {
			case len(specs) == 0 || (opts.Reserved != nil && opts.Reserved(item.Name)):
				spec = Spec{Name: item.Name, Type: TypeString, Impact: ImpactState}
			default:
				diags = append(diags, unknown(item.Name, item.Raw, declared))
				continue
			}
		}
		value, diag := bindOne(spec, item, opts)
		if diag != nil {
			diags = append(diags, *diag)
			failed[spec.Name] = true
			continue
		}
		if prev, dup := values[spec.Name]; dup {
			if prev.Canonical != value.Canonical {
				diags = append(diags, Diagnostic{
					Code:    CodeDuplicateBinding,
					Param:   spec.Name,
					Message: "parameter is supplied twice with different values",
					Source:  item.Source,
				})
			}
			continue
		}
		values[spec.Name] = value
	}

	for _, spec := range declared {
		if _, ok := values[spec.Name]; ok || failed[spec.Name] {
			continue
		}
		switch {
		case spec.Default != nil:
			// ValidateSpecs already proved the default valid for its type.
			canonical, _ := Canonicalize(spec, *spec.Default)
			values[spec.Name] = Value{
				Name: spec.Name, Type: spec.Type, Impact: spec.Impact,
				Canonical: canonical, Arg: canonical, Source: SourceDefault,
			}
		case spec.Required:
			diags = append(diags, Diagnostic{
				Code:    CodeMissingRequired,
				Param:   spec.Name,
				Message: "parameter is required and was not provided",
			})
		}
	}
	if len(diags) > 0 {
		return nil, diags.sorted()
	}

	names := make([]string, 0, len(values))
	for name := range values {
		names = append(names, name)
	}
	sort.Strings(names)
	bound := &Bound{Values: make([]Value, 0, len(names))}
	for _, name := range names {
		bound.Values = append(bound.Values, values[name])
	}
	return bound, nil
}

func bindOne(spec Spec, item Supplied, opts BindOptions) (Value, *Diagnostic) {
	source := item.Source
	if source == "" {
		source = SourceCLI
	}
	got := item.Raw
	if spec.Secret {
		got = Redacted
	}
	value := Value{
		Name: spec.Name, Type: spec.Type, Impact: spec.Impact, Secret: spec.Secret,
		Raw: item.Raw, Source: source,
	}
	if spec.Type == TypeFile {
		if opts.Files == nil {
			return Value{}, &Diagnostic{Code: CodeInputNotFound, Param: spec.Name, Message: "file inputs are not available", Got: got, Source: source}
		}
		input, diag := opts.Files.Resolve(spec.Name, item.Raw)
		if diag != nil {
			diag.Got, diag.Source = got, source
			return Value{}, diag
		}
		value.Canonical = input.Digest
		value.Arg = input.Path
		value.Input = &input
		return value, nil
	}
	canonical, diag := Canonicalize(spec, item.Raw)
	if diag != nil {
		diag.Got, diag.Source = got, source
		return Value{}, diag
	}
	value.Canonical, value.Arg = canonical, canonical
	return value, nil
}

func unknown(name string, raw string, declared map[string]Spec) Diagnostic {
	d := Diagnostic{
		Code:    CodeUnknownParameter,
		Param:   name,
		Message: "parameter is not declared",
		Source:  SourceCLI,
	}
	best, bestDist := "", 3
	for candidate := range declared {
		if dist := editDistance(name, candidate); dist < bestDist || (dist == bestDist && candidate < best) {
			best, bestDist = candidate, dist
		}
	}
	if best != "" {
		d.Message = fmt.Sprintf("parameter is not declared (did you mean %q?)", best)
	}
	return d
}

// editDistance is the Levenshtein distance used for "did you mean" hints.
func editDistance(a string, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(rb)]
}
