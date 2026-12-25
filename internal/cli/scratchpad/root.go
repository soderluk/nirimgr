// Package scratchpad provides the CLI commands for scratchpad management.
package scratchpad

import (
	"github.com/soderluk/nirimgr/internal/service/scratchpad"
	"github.com/spf13/cobra"
)

// AddCommands adds the scratch command and its sub-commands to root.
func AddCommands(root *cobra.Command, svc *scratchpad.Service) {
	scratchCmd := &cobra.Command{
		Use:   "scratch",
		Short: "Simple support for a scratchpad in Niri",
		Long: `An i3wm inspired simple scratchpad functionality for Niri.
		nirimgr scratch move - moves the currently focused window to the scratchpad workspace.
		nirimgr scratch show - moves the last window in the scratchpad workspace to the currently focused workspace.
		nirimgr scratch spawn-or-focus app-id - Spawns the specified app or focuses it if it's already running. Requires configuration for the commands and app IDs.`,
	}
	scratchCmd.AddCommand(newMoveCmd(svc), newShowCmd(svc), newSpawnCmd(svc))
	root.AddCommand(scratchCmd)
}
