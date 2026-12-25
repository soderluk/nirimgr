package event

import "github.com/soderluk/nirimgr/internal/domain/model"

// WorkspacesChanged when the workspace configuration has changed.
type WorkspacesChanged struct {
	EName
	// Workspaces contains the new workspace configuration.
	//
	// This configuration completely replaces the previous configuration. If any workspaces
	// are missing from here, then they were deleted.
	Workspaces []*model.Workspace `json:"workspaces"`
}

// WorkspaceUrgencyChanged when the workspace urgency changed.
type WorkspaceUrgencyChanged struct {
	EName
	// ID the ID of the workspace.
	ID uint64 `json:"id"`
	// Urgent tells if this workspace has an urgent window.
	Urgent bool `json:"urgent"`
}

// GetPossibleKeys extracts the workspace ID from this event.
func (w WorkspaceUrgencyChanged) GetPossibleKeys() model.PossibleKeys {
	return model.PossibleKeys{
		ID:          w.ID,
		WorkspaceID: w.ID,
	}
}

// WorkspaceActivated when a workspace was activated on an output.
type WorkspaceActivated struct {
	EName
	// ID the ID of the newly active workspace.
	ID uint64 `json:"id"`
	// Focused tells if this workspace also became focused.
	//
	// If true, this is now the single focused workspace. All other workspaces are no longer
	// focused, but they may remain active on their respective outputs.
	Focused bool `json:"focused"`
}

// GetPossibleKeys extracts the workspace ID from this event.
func (w WorkspaceActivated) GetPossibleKeys() model.PossibleKeys {
	return model.PossibleKeys{
		ID:          w.ID,
		WorkspaceID: w.ID,
	}
}

// WorkspaceActiveWindowChanged when an active window changed on a workspace.
type WorkspaceActiveWindowChanged struct {
	EName
	// WorkspaceID the ID of the workspace on which the active window changed.
	WorkspaceID uint64 `json:"workspace_id"`
	// ActiveWindowID the ID of the new active window, if any.
	ActiveWindowID uint64 `json:"active_window_id"`
}

// GetPossibleKeys extracts the workspace and window IDs from this event.
func (w WorkspaceActiveWindowChanged) GetPossibleKeys() model.PossibleKeys {
	return model.PossibleKeys{
		WorkspaceID:    w.WorkspaceID,
		ActiveWindowID: w.ActiveWindowID,
	}
}
