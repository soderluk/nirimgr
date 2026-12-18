package scratchpad

import (
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/soderluk/nirimgr/internal/common"
	"github.com/soderluk/nirimgr/internal/config"
	"github.com/soderluk/nirimgr/internal/domain/action"
	"github.com/soderluk/nirimgr/internal/domain/model"
	"github.com/soderluk/nirimgr/internal/niri"
	"github.com/spf13/cobra"
)

var showCmd = &cobra.Command{
	Use:          "show",
	Short:        "Show a window from the scratchpad",
	Long:         `Moves the last window from the scratchpad workspace to the currently active workspace. This requires niri to have a named workspace called "scratchpad" (configurable in the config.json). See README.md for more information.`,
	SilenceUsage: true, // If there's an error during running the command, don't show usage.
	RunE: func(cmd *cobra.Command, args []string) error {
		return showScratchpad(niri.NewSocketClient(), config.FromContext(cmd.Context()))
	},
}

func init() {
	ScratchCmd.AddCommand(showCmd)
}

// showScratchpad moves the last window from the scratchpad workspace to the currently active workspace.
//
// This requires niri to have a named workspace called "scratchpad". See README.md for more information.
func showScratchpad(client niri.Client, cfg *model.Config) error {
	// Show scratchpad:
	// 1. get current workspace
	// 2. list all windows in scratchpad workspace
	// 3. take latest window and move it to the current workspace

	scratchpad, _ := getWorkspace(client, cfg.ScratchpadWorkspace, cfg.ScratchpadWorkspace)
	focusedWorkspace, _ := getWorkspace(client, cfg.ScratchpadWorkspace, "focused")

	windows, err := client.ListWindows()
	if err != nil {
		slog.Error("Could not unmarshal windows", "error", err.Error())
		return errors.New("could not unmarshal windows")
	}
	// Filter the scratchpad windows.
	workspaceWindows := filterWindows(windows, func(w *model.Window) bool {
		return w.WorkspaceID == scratchpad.ID
	})

	var window *model.Window
	// Return the last window in the list, if we have any.
	if len(workspaceWindows) > 0 {
		// If we have more than one window in the scratchpad, open a launcher to select the window.
		if len(workspaceWindows) > 1 {
			// Default the launcher to fuzzel at /usr/bin/fuzzel.
			launcher := "/usr/bin/fuzzel"
			// Default to -d -w 50 (--dmenu --width 50).
			launcherOptions := "-d -w 50"
			// If the launcher and launcher options are configured, use those instead.
			if cfg.Launcher != "" {
				launcher = cfg.Launcher
			}
			if cfg.LauncherOptions != "" {
				launcherOptions = cfg.LauncherOptions
			}
			// Build the list of windows to pass to the launcher.
			command := ""
			for idx, window := range workspaceWindows {
				command += fmt.Sprintf("%d - %s\n", idx, window.Title)
			}
			// Build the full command to run.
			fullCommand := fmt.Sprintf("echo \"%s\" | %s %s | awk '{print $1}'", command, launcher, launcherOptions)
			result, err := common.RunCommand(fullCommand)
			if err != nil {
				slog.Error("Error running command", slog.String("command", fullCommand), slog.Any("error", err.Error()))
				return errors.New("could not run command")
			}
			idx, err := strconv.ParseUint(strings.Replace(string(result), "\n", "", 1), 10, 64)
			if err != nil {
				slog.Error("Could not convert result to uint64", slog.String("result", string(result)), slog.Any("error", err.Error()))
				return errors.New("could not run command")
			}
			window = workspaceWindows[idx]
		} else {
			window = workspaceWindows[len(workspaceWindows)-1]
		}

		actionList := []action.Action{
			action.MoveWindowToWorkspace{
				AName:    action.AName{Name: "MoveWindowToWorkspace"},
				WindowID: window.ID,
				Reference: action.WorkspaceReferenceArg{
					ID: focusedWorkspace.ID,
				},
				Focus: true,
			},
			// Manually focus the window, since the `Focus: true` does nothing in the above action.
			action.FocusWindow{
				AName: action.AName{Name: "FocusWindow"},
				ID:    window.ID,
			},
		}

		// If we have actions, append them to the list.
		if len(cfg.ShowScratchpadActions) > 0 {
			for _, act := range action.ParseRawActions(cfg.ShowScratchpadActions) {
				a := action.HandleDynamicIDs(act, model.PossibleKeys{
					ID:       window.ID,
					WindowID: window.ID,
				})
				actionList = append(actionList, a)
			}
		}

		for _, act := range actionList {
			if err := client.PerformAction(act); err != nil {
				return err
			}
		}
	}
	return nil
}
