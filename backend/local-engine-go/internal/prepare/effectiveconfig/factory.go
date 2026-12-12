package effectiveconfig

import "github.com/sqlrs/engine-local/internal/prepare/fileops"

// Factory binds the trusted local artifact owner to the existing S01 provider
// capability. The value and every returned ProtectedConfig retain that choice.
// See issue173-coverage-boundary-amendment-2026-12-08.md, OA06.
type Factory struct{ ops fileops.Ops }

// NewFactory selects a capability once; nil selects native filesystem operations.
func NewFactory(ops fileops.Ops) Factory {
	if ops == nil {
		ops = fileops.Native{}
	}
	return Factory{ops: ops}
}
func (f Factory) files() fileops.Ops {
	if f.ops == nil {
		return fileops.Native{}
	}
	return f.ops
}

// CreateProtected creates settings whose Close retains this factory capability.
func (f Factory) CreateProtected(options ProtectedOptions) (*ProtectedConfig, error) {
	return createProtected(options, f.files())
}

// CreatePlannedProtected creates settings at the validated durable plan locator.
func (f Factory) CreatePlannedProtected(options ProtectedOptions, ref string) (*ProtectedConfig, error) {
	return createPlannedProtected(options, ref, f.files())
}

// OpenPlannedProtected revalidates existing settings without rewriting credentials.
func (f Factory) OpenPlannedProtected(root, ref string) (*ProtectedConfig, error) {
	return openPlannedProtected(root, ref, f.files())
}
