package cli

import "io"

func PrintPlanUsage(w io.Writer) {
	io.WriteString(w, "Usage:\n")
	io.WriteString(w, "  sqlrs plan [--provenance-path <path>] [--ref <git-ref>] [--ref-mode worktree|blob] [--ref-keep-worktree] <ref>\n")
	io.WriteString(w, "  sqlrs plan:psql [--provenance-path <path>] [--ref <git-ref>] [--ref-mode worktree|blob] [--ref-keep-worktree] [--image <image-id>] [--] [psql-args...]\n")
	io.WriteString(w, "  sqlrs plan:lb [--provenance-path <path>] [--ref <git-ref>] [--ref-mode worktree|blob] [--ref-keep-worktree] -- [liquibase-args...]\n\n")
	io.WriteString(w, "Options:\n")
	io.WriteString(w, "  --provenance-path <path>  Write a JSON provenance artifact for the bound plan stage\n")
	io.WriteString(w, "  --ref <git-ref>      Read plan inputs from a selected Git revision\n")
	io.WriteString(w, "  --ref-mode <mode>    Ref mode: worktree (default) or blob\n")
	io.WriteString(w, "  --ref-keep-worktree  Keep detached worktree after exit (worktree mode only)\n")
	io.WriteString(w, "  --image <image-id>  Override base image id\n")
	io.WriteString(w, "  -p, --param NAME=VALUE       Set a parameter declared in a psql alias (repeatable)\n")
	io.WriteString(w, "  -p, --param TYPE:NAME=VALUE  Set a typed parameter for plan:psql (repeatable)\n")
	io.WriteString(w, "  -h, --help          Show help\n\n")
	io.WriteString(w, "Notes:\n")
	io.WriteString(w, "  Alias mode resolves <ref> from the current working directory.\n")
	io.WriteString(w, "  Paths inside the alias file resolve relative to that alias file.\n")
	io.WriteString(w, "  Relative provenance paths resolve from the command invocation directory.\n")
	io.WriteString(w, "  Use -- to pass flags that would otherwise conflict with sqlrs options.\n")
	io.WriteString(w, "  Under --ref, relative paths resolve from the projected current working directory in that revision.\n")
}
