package scratchpad

import (
	"github.com/soderluk/nirimgr/internal/config"
	"github.com/soderluk/nirimgr/internal/niri"
	"github.com/soderluk/nirimgr/internal/service/scratchpad"
	"github.com/spf13/cobra"
)

var moveCmd = &cobra.Command{
	Use:          "move",
	Short:        "Move the currently focused window to the scratchpad",
	Long:         `Moves the currently focused window to the scratchpad workspace. This requires niri to have a named workspace called "scratchpad". See README.md for more information.`,
	SilenceUsage: true, // If there's an error during running the command, don't show usage.
	RunE: func(cmd *cobra.Command, args []string) error {
		return scratchpad.New(niri.NewSocketClient(), config.FromContext(cmd.Context())).Move()
	},
}

func init() {
	ScratchCmd.AddCommand(moveCmd)
}
