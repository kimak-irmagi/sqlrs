package app

import "strings"

type prepareAliasInvocation struct {
	Ref             string
	GitRef          string
	RefMode         string
	RefKeepWorktree bool
	Watch           bool
	WatchSpecified  bool
	ProvenancePath  string
	// Vars holds the `-v name=value` assignments given after `--`.
	Vars       []string
	Parameters []prepareParam
}

type planAliasInvocation struct {
	Ref             string
	GitRef          string
	RefMode         string
	RefKeepWorktree bool
	ProvenancePath  string
	// Vars holds the `-v name=value` assignments given after `--`.
	Vars       []string
	Parameters []prepareParam
}

func parsePrepareAliasArgs(args []string) (prepareAliasInvocation, bool, error) {
	opts := prepareAliasInvocation{Watch: true}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--help" || arg == "-h":
			return opts, true, nil
		case arg == "--watch":
			opts.Watch = true
			opts.WatchSpecified = true
		case arg == "--no-watch":
			opts.Watch = false
			opts.WatchSpecified = true
		case isParamFlag(arg):
			param, last, err := readParamFlag(args, i, false)
			if err != nil {
				return opts, false, err
			}
			opts.Parameters = append(opts.Parameters, param)
			i = last
		case arg == "--provenance-path":
			if i+1 >= len(args) {
				return opts, false, ExitErrorf(2, "Missing value for --provenance-path")
			}
			value := strings.TrimSpace(args[i+1])
			if value == "" {
				return opts, false, ExitErrorf(2, "Missing value for --provenance-path")
			}
			opts.ProvenancePath = value
			i++
		case arg == "--ref":
			if i+1 >= len(args) {
				return opts, false, ExitErrorf(2, "Missing value for --ref")
			}
			value := strings.TrimSpace(args[i+1])
			if value == "" {
				return opts, false, ExitErrorf(2, "Missing value for --ref")
			}
			opts.GitRef = value
			i++
		case arg == "--ref-mode":
			if i+1 >= len(args) {
				return opts, false, ExitErrorf(2, "Missing value for --ref-mode")
			}
			opts.RefMode = strings.TrimSpace(args[i+1])
			i++
		case arg == "--ref-keep-worktree":
			opts.RefKeepWorktree = true
		case strings.HasPrefix(arg, "--ref="):
			value := strings.TrimSpace(strings.TrimPrefix(arg, "--ref="))
			if value == "" {
				return opts, false, ExitErrorf(2, "Missing value for --ref")
			}
			opts.GitRef = value
		case strings.HasPrefix(arg, "--ref-mode="):
			value := strings.TrimSpace(strings.TrimPrefix(arg, "--ref-mode="))
			if value == "" {
				return opts, false, ExitErrorf(2, "Missing value for --ref-mode")
			}
			opts.RefMode = value
		case arg == "--":
			vars, err := parseVarOnlyArgs(args[i+1:], "prepare")
			if err != nil {
				return opts, false, err
			}
			opts.Vars = vars
			i = len(args)
		default:
			if strings.HasPrefix(arg, "-") {
				return opts, false, ExitErrorf(2, "unknown prepare alias option: %s", arg)
			}
			if opts.Ref != "" {
				return opts, false, ExitErrorf(2, "prepare accepts exactly one alias ref")
			}
			opts.Ref = strings.TrimSpace(arg)
		}
	}
	if opts.Ref == "" {
		return opts, false, ExitErrorf(2, "missing prepare alias ref")
	}
	mode, err := normalizeRefMode(opts.GitRef, opts.RefMode, opts.RefKeepWorktree)
	if err != nil {
		return opts, false, err
	}
	opts.RefMode = mode
	if err := validatePrepareRefWatch(opts.GitRef, opts.WatchSpecified, opts.Watch); err != nil {
		return opts, false, err
	}
	return opts, false, nil
}

func parsePlanAliasArgs(args []string) (planAliasInvocation, bool, error) {
	opts := planAliasInvocation{}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--help" || arg == "-h":
			return opts, true, nil
		case arg == "--watch" || arg == "--no-watch":
			return opts, false, ExitErrorf(2, "plan does not support --watch/--no-watch")
		case isParamFlag(arg):
			param, last, err := readParamFlag(args, i, false)
			if err != nil {
				return opts, false, err
			}
			opts.Parameters = append(opts.Parameters, param)
			i = last
		case arg == "--provenance-path":
			if i+1 >= len(args) {
				return opts, false, ExitErrorf(2, "Missing value for --provenance-path")
			}
			value := strings.TrimSpace(args[i+1])
			if value == "" {
				return opts, false, ExitErrorf(2, "Missing value for --provenance-path")
			}
			opts.ProvenancePath = value
			i++
		case arg == "--ref":
			if i+1 >= len(args) {
				return opts, false, ExitErrorf(2, "Missing value for --ref")
			}
			value := strings.TrimSpace(args[i+1])
			if value == "" {
				return opts, false, ExitErrorf(2, "Missing value for --ref")
			}
			opts.GitRef = value
			i++
		case arg == "--ref-mode":
			if i+1 >= len(args) {
				return opts, false, ExitErrorf(2, "Missing value for --ref-mode")
			}
			opts.RefMode = strings.TrimSpace(args[i+1])
			i++
		case arg == "--ref-keep-worktree":
			opts.RefKeepWorktree = true
		case strings.HasPrefix(arg, "--ref="):
			value := strings.TrimSpace(strings.TrimPrefix(arg, "--ref="))
			if value == "" {
				return opts, false, ExitErrorf(2, "Missing value for --ref")
			}
			opts.GitRef = value
		case strings.HasPrefix(arg, "--ref-mode="):
			value := strings.TrimSpace(strings.TrimPrefix(arg, "--ref-mode="))
			if value == "" {
				return opts, false, ExitErrorf(2, "Missing value for --ref-mode")
			}
			opts.RefMode = value
		case arg == "--":
			vars, err := parseVarOnlyArgs(args[i+1:], "plan")
			if err != nil {
				return opts, false, err
			}
			opts.Vars = vars
			i = len(args)
		default:
			if strings.HasPrefix(arg, "-") {
				return opts, false, ExitErrorf(2, "unknown plan alias option: %s", arg)
			}
			if opts.Ref != "" {
				return opts, false, ExitErrorf(2, "plan accepts exactly one alias ref")
			}
			opts.Ref = strings.TrimSpace(arg)
		}
	}
	if opts.Ref == "" {
		return opts, false, ExitErrorf(2, "missing plan alias ref")
	}
	mode, err := normalizeRefMode(opts.GitRef, opts.RefMode, opts.RefKeepWorktree)
	if err != nil {
		return opts, false, err
	}
	opts.RefMode = mode
	return opts, false, nil
}
