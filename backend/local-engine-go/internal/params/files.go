package params

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// FilePrefix marks content digests of file inputs.
const FilePrefix = "sha256:"

// FileResolver turns the path of a file parameter into an external input with
// its content digest. Implementations must hash the file content only: the path
// never takes part in the identity.
type FileResolver interface {
	Resolve(name string, path string) (Input, *Diagnostic)
}

// DirFiles resolves file inputs on the local filesystem. Root, when set, is the
// workspace root: files resolving outside of it are rejected.
type DirFiles struct {
	Root string
}

// Resolve checks that path is an absolute regular file inside Root and streams
// its content through SHA-256 (large files are never loaded into memory). The
// content is hashed byte-exact, without line-ending normalization.
func (d DirFiles) Resolve(name string, path string) (Input, *Diagnostic) {
	fail := func(code Code, format string, args ...any) (Input, *Diagnostic) {
		return Input{}, &Diagnostic{Code: code, Param: name, Message: fmt.Sprintf(format, args...)}
	}
	if !filepath.IsAbs(path) {
		return fail(CodeInputNotFound, "file path must be absolute: %s", path)
	}
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return fail(CodeInputNotFound, "file not found: %s", path)
	}
	if d.Root != "" {
		root, err := filepath.EvalSymlinks(d.Root)
		if err != nil {
			root = d.Root
		}
		rel, err := filepath.Rel(root, real)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return fail(CodeInputOutsideWorkspace, "file is outside the workspace: %s", path)
		}
	}
	info, err := os.Stat(real)
	if err != nil || !info.Mode().IsRegular() {
		return fail(CodeInputNotFound, "not a regular file: %s", path)
	}
	f, err := os.Open(real)
	if err != nil {
		return fail(CodeInputNotFound, "cannot open file: %s", path)
	}
	defer f.Close()
	h := sha256.New()
	size, err := io.Copy(h, f)
	if err != nil {
		return fail(CodeInputNotFound, "cannot read file: %s", path)
	}
	return Input{
		Name:   name,
		Path:   path,
		Digest: FilePrefix + hex.EncodeToString(h.Sum(nil)),
		Size:   size,
	}, nil
}
