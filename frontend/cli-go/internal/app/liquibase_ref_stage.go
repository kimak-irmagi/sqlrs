package app

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/sqlrs/cli/internal/inputset"
	inputliquibase "github.com/sqlrs/cli/internal/inputset/liquibase"
)

// materializeLiquibaseRefInputs projects only the captured closure and required
// directories. Even an empty closure receives a disposable cwd, so a selected
// revision cannot borrow mutable live defaults. See the search-path amendment
// §§2–4 and SP09/SP11/SP12. Failure removes only this call's allocated stage.
func materializeLiquibaseRefInputs(logicalRoot, baseDir string, binding inputliquibase.InvocationBinding, source inputset.FileSystem) (stage string, err error) {
	stage, err = os.MkdirTemp("", "sqlrs-ref-stage-*")
	if err != nil {
		return "", err
	}
	owned := stage
	defer func() {
		if err != nil {
			err = combineBindingCleanupError(err, os.RemoveAll(owned))
			stage = ""
		}
	}()
	for _, dir := range append([]string{baseDir}, binding.Search.Roots...) {
		target, pathErr := liquibaseStagePath(logicalRoot, owned, dir)
		if pathErr != nil {
			return "", pathErr
		}
		if err := os.MkdirAll(target, 0o700); err != nil {
			return "", err
		}
	}
	for _, entry := range binding.Inputs.Entries {
		target, pathErr := liquibaseStagePath(logicalRoot, owned, entry.AbsPath)
		if pathErr != nil {
			return "", pathErr
		}
		data, readErr := source.ReadFile(entry.AbsPath)
		if readErr != nil {
			return "", readErr
		}
		actual := inputset.HashContent(data)
		if _, gitObjects := source.(inputset.BlobOIDer); gitObjects {
			// Git-facing entries use the blob object ID, rather than raw-byte
			// SHA-256. Derive it from these exact bytes, without a second lookup.
			hash := sha1.New()
			// Git SHA-256 repositories use a 64-digit object ID with the
			// same blob header. Choose from the collected immutable OID;
			// never re-read a mutable ref to discover its algorithm (F12).
			if len(entry.Hash) == sha256.Size*2 {
				hash = sha256.New()
			}
			_, _ = hash.Write([]byte(fmt.Sprintf("blob %d\x00", len(data))))
			_, _ = hash.Write(data)
			actual = hex.EncodeToString(hash.Sum(nil))
		}
		if actual != entry.Hash {
			return "", inputset.Errorf("input_changed", "Liquibase input changed during staging: %s", entry.Path)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			return "", err
		}
		if err := os.WriteFile(target, data, 0o600); err != nil {
			return "", err
		}
	}
	return owned, nil
}

// liquibaseStagePath checks lexical ownership of already bound coordinates;
// significant Unicode whitespace is part of the filename, never normalization.
func liquibaseStagePath(logicalRoot, stageRoot, value string) (string, error) {
	rel, err := filepath.Rel(logicalRoot, value)
	if err != nil {
		return "", err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", inputset.Errorf("outside_workspace", "Liquibase stage input must remain within its source root")
	}
	return filepath.Join(stageRoot, rel), nil
}
