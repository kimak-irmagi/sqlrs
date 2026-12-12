// Package fileops provides the provider-owned filesystem capability approved in
// docs/architecture/issue173-completion-program-2026-12-07.md. It owns no paths,
// credentials or persistent authority; providers retain validation and ownership.
package fileops

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// StagedFile is one temporary inode whose publication remains provider-owned.
// Close releases the handle even when a caller cannot establish its outcome.
type StagedFile interface {
	io.WriteCloser
	Name() string
	Chmod(fs.FileMode) error
	Sync() error
}

// Ops is selected once by a provider/handle, never from client configuration.
// Implementations preserve native path/mode/data semantics and must not include
// file contents in errors. Callers remain responsible for namespace authority.
type Ops interface {
	Chmod(string, fs.FileMode) error
	CreateTemp(string, string) (StagedFile, error)
	Link(string, string) error
	Lstat(string) (fs.FileInfo, error)
	Mkdir(string, fs.FileMode) error
	MkdirAll(string, fs.FileMode) error
	MkdirTemp(string, string) (string, error)
	Open(string) (io.ReadCloser, error)
	ReadDir(string) ([]fs.DirEntry, error)
	ReadFile(string) ([]byte, error)
	Remove(string) error
	RemoveAll(string) error
	Rename(string, string) error
	WriteFile(string, []byte, fs.FileMode) error
	WalkDir(string, fs.WalkDirFunc) error
}

// Native delegates to the standard library without mutable process state.
type Native struct{}

// Chmod changes only the named inode's permissions, following native semantics.
func (Native) Chmod(path string, mode fs.FileMode) error { return os.Chmod(path, mode) }

// CreateTemp allocates an exclusive temporary file owned by the caller.
func (Native) CreateTemp(dir, pattern string) (StagedFile, error) { return os.CreateTemp(dir, pattern) }

// Link publishes a hard link without replacing an existing destination.
func (Native) Link(old, new string) error { return os.Link(old, new) }

// Lstat observes the named entry without following its final link.
func (Native) Lstat(path string) (fs.FileInfo, error) { return os.Lstat(path) }

// Mkdir creates exactly one directory with native exclusivity.
func (Native) Mkdir(path string, mode fs.FileMode) error { return os.Mkdir(path, mode) }

// MkdirAll creates a provider-validated directory hierarchy.
func (Native) MkdirAll(path string, mode fs.FileMode) error { return os.MkdirAll(path, mode) }

// MkdirTemp allocates an exclusive temporary directory owned by the caller.
func (Native) MkdirTemp(dir, pattern string) (string, error) { return os.MkdirTemp(dir, pattern) }

// Open acquires a read handle; the caller owns Close.
func (Native) Open(path string) (io.ReadCloser, error) { return os.Open(path) }

// ReadDir observes the directory's immediate entries in native sorted order.
func (Native) ReadDir(path string) ([]fs.DirEntry, error) { return os.ReadDir(path) }

// ReadFile reads the named file without retaining a handle.
func (Native) ReadFile(path string) ([]byte, error) { return os.ReadFile(path) }

// Remove removes one file or empty directory; no recursive authority is inferred.
func (Native) Remove(path string) error { return os.Remove(path) }

// RemoveAll removes only a caller-validated owned staging tree.
func (Native) RemoveAll(path string) error { return os.RemoveAll(path) }

// Rename moves the completed owned staging entry with native rename semantics.
func (Native) Rename(old, new string) error { return os.Rename(old, new) }

// WriteFile writes exact provider-supplied bytes with native mode semantics.
func (Native) WriteFile(path string, data []byte, mode fs.FileMode) error {
	return os.WriteFile(path, data, mode)
}

// WalkDir traverses the validated root without following directory links.
func (Native) WalkDir(root string, visit fs.WalkDirFunc) error { return filepath.WalkDir(root, visit) }
