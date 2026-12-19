package params

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// SchemaTag versions the parameter section of the identity encoding.
const SchemaTag = "sqlrs-params-v1"

// Digest returns ParamsDigest, the parameter section of the state identity, or
// "" when there are no bound parameters. The empty result means "omit the
// section" so StateIds of recipes without parameters stay unchanged (backward
// compatibility B1).
//
// Encoding (model, "Hash encoding"): fields are written as
// `key=<byte length>:<value>\n`, the same framing as the engine's state hasher,
// in order of parameter name:
//
//	params_schema=<..>:sqlrs-params-v1
//	param:<name>=<..>:<type>:<canonical>      non-file values
//	input:<name>=<..>:file:sha256:<hex>       file inputs
//
// File parameters contribute their content digest. The type tag takes part in
// the encoding, so int 1 and string "1" differ.
func (b *Bound) Digest() string {
	if b == nil || len(b.Values) == 0 {
		return ""
	}
	h := sha256.New()
	write := func(key string, value string) {
		fmt.Fprintf(h, "%s=%d:%s\n", key, len(value), value)
	}
	write("params_schema", SchemaTag)
	// Values are sorted by name. Value parameters are written first, then file
	// inputs, so adding a file input never reorders the value section.
	for _, v := range b.Values {
		if v.Type == TypeFile {
			continue
		}
		write("param:"+v.Name, string(v.Type)+":"+v.Canonical)
	}
	for _, v := range b.Values {
		if v.Type != TypeFile {
			continue
		}
		write("input:"+v.Name, "file:"+v.Canonical)
	}
	return hex.EncodeToString(h.Sum(nil))
}
