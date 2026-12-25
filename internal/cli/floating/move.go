package floating

import (
	"strconv"

	"github.com/soderluk/nirimgr/internal/service/floating"
	"github.com/spf13/cobra"
)

// newMoveCmd returns the command that moves a floating window to the left/right/top/bottom edges.
//
// This is from https://github.com/YaLTeR/niri/discussions/1656#discussioncomment-14268880
func newMoveCmd(svc *floating.Service) *cobra.Command {
	return &cobra.Command{
		Use:          "move",
		Short:        "Moves a floating window to the left/right/top/bottom edges of the screen.",
		SilenceUsage: true, // If there's an error during running the command, don't show usage.
		Args:         cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			// Note: The border must be at minimum 1, because if it's 0, the "newX" will be empty.
			border := float64(1)
			if len(args) > 1 {
				border, _ = strconv.ParseFloat(args[1], 64)
			}
			return svc.MoveToEdge(args[0], border)
		},
	}
}
