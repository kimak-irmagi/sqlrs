package params

// ManifestEntry describes one bound parameter for diagnostics and audit.
type ManifestEntry struct {
	Name       string `json:"name"`
	Type       Type   `json:"type"`
	Impact     Impact `json:"impact"`
	Secret     bool   `json:"secret,omitempty"`
	Source     string `json:"source"`
	Value      string `json:"value,omitempty"`
	Digest     string `json:"digest,omitempty"`
	Size       int64  `json:"size,omitempty"`
	InIdentity bool   `json:"in_identity"`
}

// Manifest is the machine-readable BoundRecipe summary: which parameters were
// bound, which of them influence the identity, and the resulting ParamsDigest.
// Secrets appear only as Redacted; file inputs appear with name, size and digest
// but never with their path.
type Manifest struct {
	Schema       string          `json:"schema"`
	Params       []ManifestEntry `json:"params"`
	ParamsDigest string          `json:"params_digest,omitempty"`
}

// Manifest builds the manifest of a bound set.
func (b *Bound) Manifest() Manifest {
	m := Manifest{Schema: SchemaTag, Params: []ManifestEntry{}}
	if b == nil {
		return m
	}
	for _, v := range b.Values {
		entry := ManifestEntry{
			Name:       v.Name,
			Type:       v.Type,
			Impact:     v.Impact,
			Secret:     v.Secret,
			Source:     v.Source,
			InIdentity: v.Impact == ImpactState && !v.Secret,
		}
		switch {
		case v.Secret:
			entry.Value = Redacted
		case v.Type == TypeFile && v.Input != nil:
			entry.Digest, entry.Size = v.Input.Digest, v.Input.Size
		default:
			entry.Value = v.Canonical
		}
		m.Params = append(m.Params, entry)
	}
	m.ParamsDigest = b.Digest()
	return m
}
