// UC19: test-only owner construction. Bodies and signatures are retained unchanged.
package prepare

import "path/filepath"

func newLiquibaseProjectionOwner(root string, authority projectionAuthority) (*liquibaseProjectionOwner, error) {
	return newLiquibaseProjectionOwnerWithIO(root, authority, ownedArtifactIO{})
}

// newLiquibaseProjectionOwnerWithIO retains the selected pair before inspecting
// the root. It grants no SQLite allocation authority (OA01).
func newLiquibaseProjectionOwnerWithIO(root string, authority projectionAuthority, io ownedArtifactIO) (*liquibaseProjectionOwner, error) {
	if !filepath.IsAbs(root) || authority == nil {
		return nil, errLiquibaseProjection
	}
	owner := &liquibaseProjectionOwner{root: filepath.Clean(root), authority: authority, io: io.withDefaults()}
	if err := owner.directory(owner.root, true); err != nil {
		return nil, err
	}
	return owner, nil
}
