package prepare

import (
	"os"

	"github.com/sqlrs/engine-local/internal/prepare/effectiveconfig"
	"github.com/sqlrs/engine-local/internal/prepare/fileops"
)

// ownedArtifactIO is an immutable per-service capability. It owns no durable
// authority. Handles retain its value; requests/configuration cannot supply it.
// See issue173-coverage-boundary-amendment-2026-12-08.md, structure and OA01.
type ownedArtifactIO struct {
	ops    fileops.Ops
	marker projectionMarkerIO
}
type projectionPendingFile interface {
	Write([]byte) (int, error)
	Sync() error
	Close() error
}
type projectionMarkerIO interface {
	CreatePending(string) (projectionPendingFile, error)
	PublishOwner(string, string) error
	SyncDirectory(string) error
}
type nativeProjectionMarkerIO struct{}

func (nativeProjectionMarkerIO) CreatePending(path string) (projectionPendingFile, error) {
	f, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return nil, e
	}
	return f, nil
}
func (nativeProjectionMarkerIO) PublishOwner(from, to string) error {
	return publishProjectionOwner(from, to)
}
func (nativeProjectionMarkerIO) SyncDirectory(path string) error {
	return syncProjectionDirectory(path)
}
func (io ownedArtifactIO) withDefaults() ownedArtifactIO {
	if io.ops == nil {
		io.ops = fileops.Native{}
	}
	if io.marker == nil {
		io.marker = nativeProjectionMarkerIO{}
	}
	return io
}

// selectOwnedArtifactIOLocked freezes the pair under projectionMu without IO.
func (m *PrepareService) selectOwnedArtifactIOLocked() ownedArtifactIO {
	if m.selectedOwnedIO == nil {
		selected := m.ownedIO.withDefaults()
		m.selectedOwnedIO = &selected
	}
	return *m.selectedOwnedIO
}
func (m *PrepareService) localOwnedArtifactIO() ownedArtifactIO {
	m.projectionMu.Lock()
	defer m.projectionMu.Unlock()
	return m.selectOwnedArtifactIOLocked()
}
func (m *PrepareService) ownedConfigFactory() effectiveconfig.Factory {
	return effectiveconfig.NewFactory(m.localOwnedArtifactIO().ops)
}
func (o *liquibaseProjectionOwner) files() fileops.Ops { return o.io.withDefaults().ops }
func (o *liquibaseProjectionOwner) directory(path string, create bool) error {
	return projectionDirectoryWithOps(path, create, o.files())
}
