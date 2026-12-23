package prepare

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/sqlrs/engine-local/internal/dbms"
	engineRuntime "github.com/sqlrs/engine-local/internal/runtime"
)

type issue171CheckpointDBObserver struct {
	dbms.Connector
	runtime *issue174WorkflowRuntime
	stopped map[string]bool
	checks  int
}

func (d *issue171CheckpointDBObserver) PrepareSnapshot(ctx context.Context, instance engineRuntime.Instance) error {
	if err := d.Connector.PrepareSnapshot(ctx, instance); err != nil {
		return err
	}
	d.stopped[instance.ID] = true
	return nil
}

func (d *issue171CheckpointDBObserver) ResumeSnapshot(ctx context.Context, instance engineRuntime.Instance) error {
	if err := d.Connector.ResumeSnapshot(ctx, instance); err != nil {
		return err
	}
	d.stopped[instance.ID] = false
	return nil
}

func (d *issue171CheckpointDBObserver) VerifySnapshotReady(ctx context.Context, instance engineRuntime.Instance) error {
	d.checks++
	if !d.stopped[instance.ID] {
		return errors.New("test: original database is not stopped")
	}
	_, err := d.runtime.InspectManaged(ctx, instance.Binding)
	return err
}

func issue171ImmutableFiles(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return errors.New("immutable fixture contains a link")
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		files[relative] = issue174WorkflowDigest(data)
		return nil
	})
	if err != nil || len(files) == 0 {
		t.Fatal("real immutable artifacts prerequisite", err)
	}
	return files
}
