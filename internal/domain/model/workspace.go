package model

import "errors"

// Workspace is the workspace.
type Workspace struct {
	// ID is the unique ID of this workspace.
	//
	// This id remains constant regardless of the workspace moving around and across monitors.
	// Do not assume that workspace IDs will always increase without wrapping, or start at 1.
	// That is an implementation detail subject to change.
	// For example, IDs may change to be randomly generated for each new workspace.
	ID uint64 `json:"id"`
	// Idx is the index of the workspace on this monitor.
	//
	// This is the same index you can use for requests like niri msg action focus-workspace.
	// This index will change as you move and re-order workspace. It is merely the workspace's
	// current position on its monitor. Workspaces on different monitors can have the same index.
	// If you need a unique workspace id that doesn’t change, see Id.
	Idx uint8 `json:"idx"`
	// Name is the optional name of the workspace.
	Name string `json:"name"`
	// Output is the name of the output that the workspace is on.
	//
	// Can be None if no outputs are currently connected.
	Output string `json:"output"`
	// IsUrgent tells whether the workspace currently has an urgent window in its output.
	IsUrgent bool `json:"is_urgent"`
	// IsActive tells whether the workspace is currently active on its output.
	//
	// Every output has one active workspace, the one that is currently visible on that output.
	IsActive bool `json:"is_active"`
	// IsFocused tells whether the workspace is currently focused.
	//
	// There's only one focused workspace across all outputs.
	IsFocused bool `json:"is_focused"`
	// ActiveWindowID is the ID of the active window on this workspace, if any.
	ActiveWindowID uint64 `json:"active_window_id"`
	// Matched tells if the workspace matches a rule defined by nirimgr rules.
	//
	// This is not a part of the Niri Workspace model.
	Matched bool
}

// WorkspaceSlice is a wrapper for workspaces.
type WorkspaceSlice struct {
	Workspaces []*Workspace
}

// First returns the first workspace in the workspace slice.
func (ws WorkspaceSlice) First() (*Workspace, error) {
	if len(ws.Workspaces) == 0 {
		return nil, errors.New("no workspaces matched given filter")
	}
	return ws.Workspaces[0], nil
}

// Overview is the overview information.
type Overview struct {
	// IsOpen tells whether the overview is currently open or not.
	IsOpen bool `json:"is_open"`
}
