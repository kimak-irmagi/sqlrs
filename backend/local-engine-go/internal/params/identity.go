package params

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// SchemaTag versions the parameter section of the identity encoding.
const SchemaTag = "sqlrs-params-v1"

// Digest returns ParamsDigest, the parameter section of the state identity, or
// "" when the run has no parameter that belongs to the identity. The empty
// result means "omit the section" so StateIds of recipes without state
// parameters stay unchanged (backward compatibility B1).
//
// Encoding (model, "Hash encoding"): fields are written as
// `key=<byte length>:<value>\n`, the same framing as the engine's state hasher,
// in order of parameter name:
//
//	params_schema=<..>:sqlrs-params-v1
//	param:<name>=<..>:<type>:<canonical>      non-file state values
//	input:<name>=<..>:file:sha256:<hex>       file inputs with the state role
//
// Execution-only parameters are skipped; file paths are never written. The type
// tag takes part in the encoding, so int 1 and string "1" differ.
func (b *Bound) Digest() string {
	if b == nil {
		return ""
	}
	h := sha256.New()
	write := func(key string, value string) {
		fmt.Fprintf(h, "%s=%d:%s\n", key, len(value), value)
	}
	write("params_schema", SchemaTag)
	count := 0
	// Values are sorted by name. Value parameters are written first, then file
	// inputs, so adding a file input never reorders the value section.
	for _, v := range b.Values {
		if v.Impact != ImpactState || v.Secret || v.Type == TypeFile {
			continue
		}
		write("param:"+v.Name, string(v.Type)+":"+v.Canonical)
		count++
	}
	for _, v := range b.Values {
		if v.Impact != ImpactState || v.Secret || v.Type != TypeFile {
			continue
		}
		write("input:"+v.Name, "file:"+v.Canonical)
		count++
	}
	if count == 0 {
		return ""
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Inputs returns the external file inputs of the run, sorted by parameter name.
func (b *Bound) Inputs() []Input {
	if b == nil {
		return nil
	}
	var out []Input
	for _, v := range b.Values {
		if v.Input != nil {
			out = append(out, *v.Input)
		}
	}
	return out
}
