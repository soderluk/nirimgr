package scratchpad

import (
	"encoding/json"
	"fmt"

	"github.com/soderluk/nirimgr/internal/domain/model"
)

// getWorkspace returns a workspace.
//
// Given the wtype, we return either the named scratchpad workspace, focused or active workspace.
func (s *Service) getWorkspace(wtype string) (*model.Workspace, error) {
	workspaces, err := s.client.ListWorkspaces()
	if err != nil {
		return nil, err
	}

	// If the scratchpad workspace is not configured, default to "scratchpad"
	scratchpadWorkspace := s.cfg.ScratchpadWorkspace
	if scratchpadWorkspace == "" {
		scratchpadWorkspace = "scratchpad"
	}
	// If the wtype is not given, default to the scratchpad workspace
	if wtype == "" {
		wtype = scratchpadWorkspace
	}
	for _, workspace := range workspaces {
		switch wtype {
		case scratchpadWorkspace:
			if workspace.Name == scratchpadWorkspace {
				return workspace, nil
			}
		case "focused":
			if workspace.IsFocused {
				return workspace, nil
			}
		case "active":
			if workspace.IsActive {
				return workspace, nil
			}
		default:
			return nil, fmt.Errorf("invalid type '%v'", wtype)
		}
	}
	return nil, fmt.Errorf("no workspace found matching '%v'", wtype)
}

// getFocusedWindow returns the currently focused window, or nil if no window is focused.
func (s *Service) getFocusedWindow() (*model.Window, error) {
	data, err := s.client.Send(model.FocusedWindow)
	if err != nil {
		return nil, err
	}

	var window *model.Window
	if err := json.Unmarshal(data, &window); err != nil {
		return nil, err
	}
	return window, nil
}
