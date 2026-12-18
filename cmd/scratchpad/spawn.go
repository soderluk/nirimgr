package scratchpad

import (
	"github.com/soderluk/nirimgr/internal/config"
	"github.com/soderluk/nirimgr/internal/niri"
	"github.com/soderluk/nirimgr/internal/service/scratchpad"
	"github.com/spf13/cobra"
)

var spawnCmd = &cobra.Command{
	Use:          "spawn-or-focus [app-id]",
	Short:        "Spawn an app or focus it if already running",
	Long:         `Spawns the specified app or focuses it if it's already running. Requires configuration for the commands and app IDs.`,
	Args:         cobra.ExactArgs(1),
	SilenceUsage: true, // If there's an error during running the command, don't show usage.
	RunE: func(cmd *cobra.Command, args []string) error {
		return scratchpad.New(niri.NewSocketClient(), config.FromContext(cmd.Context())).SpawnOrFocus(args[0])
	},
}

func init() {
	ScratchCmd.AddCommand(spawnCmd)
}
