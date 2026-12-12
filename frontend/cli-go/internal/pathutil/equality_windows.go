package pathutil

import "strings"

// sameNormalizedLocalPath follows Windows case-insensitive local identity.
// See issue173-coverage-boundary-amendment-2026-12-08.md, P01.
func sameNormalizedLocalPath(left, right string) bool { return strings.EqualFold(left, right) }
