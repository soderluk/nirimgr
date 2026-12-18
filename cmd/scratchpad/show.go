package scratchpad

import (
	"github.com/soderluk/nirimgr/internal/config"
	"github.com/soderluk/nirimgr/internal/niri"
	"github.com/soderluk/nirimgr/internal/service/scratchpad"
	"github.com/spf13/cobra"
)

var showCmd = &cobra.Command{
	Use:          "show",
	Short:        "Show a window from the scratchpad",
	Long:         `Moves the last window from the scratchpad workspace to the currently active workspace. This requires niri to have a named workspace called "scratchpad" (configurable in the config.json). See README.md for more information.`,
	SilenceUsage: true, // If there's an error during running the command, don't show usage.
	RunE: func(cmd *cobra.Command, args []string) error {
		return scratchpad.New(niri.NewSocketClient(), config.FromContext(cmd.Context())).Show()
	},
}

func init() {
	ScratchCmd.AddCommand(showCmd)
}
