package main

import (
	"fmt"
	"os"

	"github.com/arm/topo/internal/output/printable"
	outputworkflows "github.com/arm/topo/internal/output/workflows"
	"github.com/arm/topo/internal/workflows"
	"github.com/spf13/cobra"
)

var workflowsShowCmd = &cobra.Command{
	Use:   "show <workflow-name>",
	Short: "Show the steps of a specific workflow",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true

		name := args[0]
		w := workflows.Get(name)
		if w == nil {
			return fmt.Errorf("unknown workflow %q: run `topo workflows` to list available workflows", name)
		}

		return printable.Print(
			outputworkflows.Detail(*w),
			os.Stdout,
			resolveOutput(cmd),
		)
	},
}

func init() {
	workflowsCmd.AddCommand(workflowsShowCmd)
}
