package main

import (
	"strings"
	"testing"

	"github.com/arm/topo/internal/workflows"
	"github.com/stretchr/testify/assert"
)

// TestWorkflowStepsReferenceRealCommands is a drift guard: it asserts that
// every step in every workflow points at a topo subcommand that actually
// exists. The motivation is that workflows are documentation, and the
// fastest way for documentation to rot is for an underlying command to be
// renamed or removed without anyone noticing. Failing this test forces the
// workflow content to be updated alongside any such change.
func TestWorkflowStepsReferenceRealCommands(t *testing.T) {
	for _, w := range workflows.All {
		t.Run(w.Name, func(t *testing.T) {
			for _, step := range w.Steps {
				args, ok := topoArgs(step.Command)
				if !ok {
					// Steps that don't start with `topo` (e.g. `cd hello-world`)
					// are intentionally allowed; they describe shell context, not
					// topo invocations.
					continue
				}

				// rootCmd.Find walks into the command tree as far as it can,
				// consuming tokens that match subcommand names and stopping at
				// the first token that doesn't. If nothing matches it returns
				// rootCmd itself, which signals an unknown subcommand.
				found, _, err := rootCmd.Find(args)

				assert.NoErrorf(t, err, "step %q failed to resolve to a command", step.Command)
				assert.NotSamef(t, rootCmd, found,
					"step %q does not name any registered topo subcommand", step.Command)
			}
		})
	}
}

// topoArgs returns the argument list to pass to rootCmd.Find for the given
// step command, or false if the command is not a topo invocation. It strips
// leading flags from each token (we only want positional args) but leaves
// later positional arguments intact — Find will simply not consume them
// once it stops matching subcommand names.
func topoArgs(command string) ([]string, bool) {
	fields := strings.Fields(command)
	if len(fields) == 0 || fields[0] != "topo" {
		return nil, false
	}

	var args []string
	for _, f := range fields[1:] {
		if strings.HasPrefix(f, "-") {
			// We deliberately stop on the first flag rather than skipping it,
			// because flags can take values and disambiguating that without a
			// real parser is fragile. All current workflows put any
			// subcommand path before any flag, which is the natural ordering.
			break
		}
		args = append(args, f)
	}

	return args, len(args) > 0
}
