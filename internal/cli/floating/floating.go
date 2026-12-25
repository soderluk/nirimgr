// Package floating provides the CLI commands for floating window management.
package floating

import (
	"github.com/soderluk/nirimgr/internal/service/floating"
	"github.com/spf13/cobra"
)

// AddCommands adds the floating command and its sub-commands to root.
func AddCommands(root *cobra.Command, svc *floating.Service) {
	floatingCmd := &cobra.Command{
		Use:   "floating",
		Short: "Main command for floating windows. See --help for the sub-commands.",
	}
	floatingCmd.AddCommand(newMoveCmd(svc))
	root.AddCommand(floatingCmd)
}
