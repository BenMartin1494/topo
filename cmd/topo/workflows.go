package main

import (
	"os"

	"github.com/arm/topo/internal/output/printable"
	outputworkflows "github.com/arm/topo/internal/output/workflows"
	"github.com/arm/topo/internal/workflows"
	"github.com/spf13/cobra"
)

var workflowsCmd = &cobra.Command{
	Use:     "workflows",
	Aliases: []string{"wf"},
	Short:   "List common end-to-end workflows for using topo",
	Long: `List common end-to-end workflows for using topo.

Workflows describe how topo's individual commands fit together to accomplish
a goal — for example, preparing a new host, trying an example project, or
iterating on a single service. They are intended to make topo discoverable
to both humans and language-model assistants reading topo's output.

Use "topo workflows show <name>" to see the steps of a specific workflow.`,
	Args: cobra.ExactArgs(0),
	RunE: func(cmd *cobra.Command, _ []string) error {
		cmd.SilenceUsage = true
		return printable.Print(
			outputworkflows.Collection(workflows.All),
			os.Stdout,
			resolveOutput(cmd),
		)
	},
}

func init() {
	rootCmd.AddCommand(workflowsCmd)
}
