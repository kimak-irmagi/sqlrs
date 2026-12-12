package prepare

import "syscall"

// F05 reuses the capacity classifier fixture from #174 execution publication.
// This error is returned through an existing test collaborator, not a new seam.
type issue174ExecutionNoSpace struct{}

func (issue174ExecutionNoSpace) Error() string        { return "private storage operation refused" }
func (issue174ExecutionNoSpace) Is(target error) bool { return target == syscall.ENOSPC }
