//go:build !windows

package pathutil

// sameNormalizedLocalPath preserves exact normalized identity outside Windows.
// See issue173-coverage-boundary-amendment-2026-12-08.md, P01.
func sameNormalizedLocalPath(left, right string) bool { return left == right }
