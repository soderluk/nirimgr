package cli

import (
	"github.com/soderluk/nirimgr/internal/service/eventhandler"
	"github.com/spf13/cobra"
)

// newEventsCmd returns the command that listens to the niri event stream.
func newEventsCmd(svc *eventhandler.Service) *cobra.Command {
	return &cobra.Command{
		Use:   "events",
		Short: "Listen to niri event stream and act to events.",
		Long: `This command listens to the niri event stream, and when an event is seen,
		acts on it as defined in the configuration. See config.json rules section.`,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return svc.Run()
		},
	}
}
