package scratchpad

import (
	"github.com/soderluk/nirimgr/internal/service/scratchpad"
	"github.com/spf13/cobra"
)

// newMoveCmd returns the command that moves the focused window to the scratchpad.
func newMoveCmd(svc *scratchpad.Service) *cobra.Command {
	return &cobra.Command{
		Use:          "move",
		Short:        "Move the currently focused window to the scratchpad",
		Long:         `Moves the currently focused window to the scratchpad workspace. This requires niri to have a named workspace called "scratchpad". See README.md for more information.`,
		SilenceUsage: true, // If there's an error during running the command, don't show usage.
		RunE: func(cmd *cobra.Command, args []string) error {
			return svc.Move()
		},
	}
}
