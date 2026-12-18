package scratchpad

import (
	"log/slog"
	"os"
	"strings"

	"github.com/soderluk/nirimgr/internal/config"
	"github.com/soderluk/nirimgr/internal/domain/action"
	"github.com/soderluk/nirimgr/internal/domain/model"
	"github.com/soderluk/nirimgr/internal/niri"
	"github.com/spf13/cobra"
)

var spawnCmd = &cobra.Command{
	Use:   "spawn-or-focus [app-id]",
	Short: "Spawn an app or focus it if already running",
	Long:  `Spawns the specified app or focuses it if it's already running. Requires configuration for the commands and app IDs.`,
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		spawnOrFocus(niri.NewSocketClient(), config.FromContext(cmd.Context()), args[0])
	},
}

func init() {
	ScratchCmd.AddCommand(spawnCmd)
}

// spawnOrFocus will spawn a specified window or focus it if it's already open.
//
// This is heavily inspired by the discussion over here: https://github.com/YaLTeR/niri/discussions/329#discussioncomment-13378697
// I adapted the functionality to be supported in nirimgr. The commands and app id's are configurable in the config.json.
func spawnOrFocus(client niri.Client, cfg *model.Config, arg string) {
	windows, err := client.ListWindows()
	if err != nil {
		slog.Error("Could not list windows", "error", err.Error())
		os.Exit(1)
	}

	var matchedWindow *model.Window
	command, err := cfg.SpawnOrFocus.Command(arg)
	if err != nil {
		slog.Error("Could not get command", "error", err.Error())
		os.Exit(1)
	}
	for _, window := range windows {
		for _, rule := range cfg.SpawnOrFocus.Rules {
			if rule.WindowMatches(*window) {
				slog.Debug("Trying window", "appId", window.AppID)
				// If the app id doesn't contain the given argument, skip this window.
				if !strings.Contains(window.AppID, arg) {
					continue
				}
				slog.Debug("Window matches rule", "window", window.AppID, "rule", rule)
				matchedWindow = window
				break
			}
		}
	}
	var act action.Action
	if matchedWindow != nil {
		slog.Debug("matched window", "window", matchedWindow.Title)
		if matchedWindow.IsFocused {
			act = action.FocusWindowPrevious{AName: action.AName{Name: "FocusWindowPrevious"}}
		} else {
			act = action.FocusWindow{AName: action.AName{Name: "FocusWindow"}, ID: matchedWindow.ID}
		}
	} else {
		slog.Debug("Didn't match any window, spawning command", "cmd", command)
		act = action.Spawn{AName: action.AName{Name: "Spawn"}, Command: command}
	}
	if err := client.PerformAction(act); err != nil {
		slog.Error("Could not perform action", "action", act.GetName(), "error", err.Error())
		os.Exit(1)
	}
}
