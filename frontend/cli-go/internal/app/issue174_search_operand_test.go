package app

import "strings"

// searchConsumerOperand observes an emitted operand without applying search
// semantics. It preserves the CN05.1 observation boundary from
// docs/architecture/issue89-cli-coverage-followup-2026-10-27.md; expected roots
// remain literal fixture coordinates rather than product-normalized values.
func searchConsumerOperand(args []string, names ...string) (string, bool) {
	for i, arg := range args {
		for _, name := range names {
			if arg == name && i+1 < len(args) {
				return args[i+1], true
			}
			if strings.HasPrefix(arg, name+"=") {
				return strings.TrimPrefix(arg, name+"="), true
			}
		}
	}
	return "", false
}
