package pathutil

import "testing"

// F14: absent path values remain absent during equality checks and must not
// alias the current directory merely because filepath.Clean maps empty to dot.
func TestIssue173EmptyPathIdentity(t *testing.T) {
	if !SameLocalPath("", " \t ") {
		t.Fatal("empty path spellings differ")
	}
	if SameLocalPath("", ".") || SameLocalPath(".", "\t") {
		t.Fatal("absent path acquired cwd identity")
	}
}
