// Package scratchpad implements the scratchpad use cases.
//
// The scratchpad is a named niri workspace (default "scratchpad") where windows
// are parked and brought back from, inspired by the i3wm scratchpad.
package scratchpad

import (
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/soderluk/nirimgr/internal/domain/action"
	"github.com/soderluk/nirimgr/internal/domain/model"
	"github.com/soderluk/nirimgr/internal/niri"
)

const (
	// defaultLauncher is used to select a window when the scratchpad has more than one.
	defaultLauncher = "/usr/bin/fuzzel"
	// defaultLauncherOptions are passed to the defaultLauncher (--dmenu --width 50).
	defaultLauncherOptions = "-d -w 50"
)

// Service implements the scratchpad use cases.
type Service struct {
	client niri.Client
	cfg    *model.Config
}

// New returns a new Service using the given niri client and configuration.
func New(client niri.Client, cfg *model.Config) *Service {
	return &Service{client: client, cfg: cfg}
}

// Move moves the currently focused window to the scratchpad workspace.
//
// This requires niri to have a named workspace called "scratchpad". See README.md for more information.
func (s *Service) Move() error {
	// Move to scratchpad:
	// 1. get scratch workspace
	// 2. get focused window
	// 3. move window to floating
	// 4. move floating window to scratchpad workspace, focus=false
	scratchpad, err := s.getWorkspace(s.cfg.ScratchpadWorkspace)
	if err != nil {
		return fmt.Errorf("could not get scratchpad workspace: %w", err)
	}
	focusedWindow, err := s.getFocusedWindow()
	if err != nil {
		return fmt.Errorf("could not get focused window: %w", err)
	}
	if focusedWindow == nil {
		return fmt.Errorf("no focused window")
	}

	actionList := []action.Action{
		action.MoveWindowToWorkspace{
			AName:    action.AName{Name: "MoveWindowToWorkspace"},
			WindowID: focusedWindow.ID,
			Reference: action.WorkspaceReferenceArg{
				ID: scratchpad.ID,
			},
			Focus: false,
		},
		action.MoveWindowToFloating{
			AName: action.AName{Name: "MoveWindowToFloating"},
			ID:    focusedWindow.ID,
		},
	}

	for _, act := range actionList {
		if err := s.client.PerformAction(act); err != nil {
			slog.Error("Could not perform action", "action", act.GetName(), "error", err.Error())
		}
	}
	return nil
}

// Show moves the last window from the scratchpad workspace to the currently focused workspace.
//
// If the scratchpad has more than one window, the configured launcher is used to select one.
// This requires niri to have a named workspace called "scratchpad". See README.md for more information.
func (s *Service) Show() error {
	// Show scratchpad:
	// 1. get current workspace
	// 2. list all windows in scratchpad workspace
	// 3. take latest window and move it to the current workspace
	scratchpad, err := s.getWorkspace(s.cfg.ScratchpadWorkspace)
	if err != nil {
		return fmt.Errorf("could not get scratchpad workspace: %w", err)
	}
	focusedWorkspace, err := s.getWorkspace("focused")
	if err != nil {
		return fmt.Errorf("could not get focused workspace: %w", err)
	}

	windows, err := s.client.ListWindows()
	if err != nil {
		return fmt.Errorf("could not list windows: %w", err)
	}
	workspaceWindows := model.FilterWindows(windows, func(w *model.Window) bool {
		return w.WorkspaceID == scratchpad.ID
	})
	if len(workspaceWindows) == 0 {
		return nil
	}

	window := workspaceWindows[len(workspaceWindows)-1]
	// If we have more than one window in the scratchpad, open a launcher to select the window.
	if len(workspaceWindows) > 1 {
		window, err = s.selectWindow(workspaceWindows)
		if err != nil {
			return err
		}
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

	// Append the configured actions, if any.
	for _, act := range action.ParseRawActions(s.cfg.ShowScratchpadActions) {
		actionList = append(actionList, action.HandleDynamicIDs(act, model.PossibleKeys{
			ID:       window.ID,
			WindowID: window.ID,
		}))
	}

	for _, act := range actionList {
		if err := s.client.PerformAction(act); err != nil {
			return err
		}
	}
	return nil
}

// SpawnOrFocus spawns the configured command for appID, or focuses its window if it's already open.
//
// If the matching window is already focused, the previously focused window is focused instead.
// This is heavily inspired by the discussion over here: https://github.com/YaLTeR/niri/discussions/329#discussioncomment-13378697
// The commands and app id's are configurable in the config.json.
func (s *Service) SpawnOrFocus(appID string) error {
	windows, err := s.client.ListWindows()
	if err != nil {
		return fmt.Errorf("could not list windows: %w", err)
	}

	command, err := s.cfg.SpawnOrFocus.Command(appID)
	if err != nil {
		return fmt.Errorf("could not get command: %w", err)
	}

	var matchedWindow *model.Window
	for _, window := range windows {
		for _, rule := range s.cfg.SpawnOrFocus.Rules {
			if rule.WindowMatches(*window) {
				slog.Debug("Trying window", "appId", window.AppID)
				// If the app id doesn't contain the given argument, skip this window.
				if !strings.Contains(window.AppID, appID) {
					continue
				}
				slog.Debug("Window matches rule", "window", window.AppID, "rule", rule)
				matchedWindow = window
				break
			}
		}
	}

	var act action.Action
	switch {
	case matchedWindow == nil:
		slog.Debug("Didn't match any window, spawning command", "cmd", command)
		act = action.Spawn{AName: action.AName{Name: "Spawn"}, Command: command}
	case matchedWindow.IsFocused:
		slog.Debug("matched window", "window", matchedWindow.Title)
		act = action.FocusWindowPrevious{AName: action.AName{Name: "FocusWindowPrevious"}}
	default:
		slog.Debug("matched window", "window", matchedWindow.Title)
		act = action.FocusWindow{AName: action.AName{Name: "FocusWindow"}, ID: matchedWindow.ID}
	}

	if err := s.client.PerformAction(act); err != nil {
		return fmt.Errorf("could not perform action %s: %w", act.GetName(), err)
	}
	return nil
}

// selectWindow lets the user pick one of the windows with the configured launcher.
func (s *Service) selectWindow(windows []*model.Window) (*model.Window, error) {
	launcher := defaultLauncher
	launcherOptions := defaultLauncherOptions
	if s.cfg.Launcher != "" {
		launcher = s.cfg.Launcher
	}
	if s.cfg.LauncherOptions != "" {
		launcherOptions = s.cfg.LauncherOptions
	}

	// Build the list of windows to pass to the launcher.
	var list strings.Builder
	for idx, window := range windows {
		fmt.Fprintf(&list, "%d - %s\n", idx, window.Title)
	}
	fullCommand := fmt.Sprintf("echo \"%s\" | %s %s | awk '{print $1}'", list.String(), launcher, launcherOptions)

	result, err := runCommand(fullCommand)
	if err != nil {
		slog.Error("Error running command", slog.String("command", fullCommand), slog.Any("error", err.Error()))
		return nil, fmt.Errorf("could not run command: %w", err)
	}
	idx, err := strconv.ParseUint(strings.Replace(string(result), "\n", "", 1), 10, 64)
	if err != nil {
		return nil, fmt.Errorf("could not parse launcher selection %q: %w", string(result), err)
	}
	if idx >= uint64(len(windows)) {
		return nil, fmt.Errorf("launcher selection %d out of range", idx)
	}
	return windows[idx], nil
}
