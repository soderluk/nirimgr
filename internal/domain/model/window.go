package model

import "errors"

// Window contains the details of a window.
type Window struct {
	// ID is the unique ID of this window.
	//
	// This ID remains constant while this window is open.
	//
	// Do not assume that window IDs will always increase without wrapping, or start at 1.
	// That is an implementation detail subject to change. For example, IDs may change to be
	// randomly generated for each new window.
	ID uint64 `json:"id"`
	// Title is the window title, if set.
	Title string `json:"title"`
	// AppID is the application ID, if set.
	AppID string `json:"app_id"`
	// Pid is the process ID that created the Wayland connection for this window, if known.
	//
	// Currently, windows created by xdg-desktop-portal-gnome will have a None PID, but this
	// may change in the future.
	Pid int `json:"pid"`
	// WorkspaceID is the ID of the workspace this window is on, if any.
	WorkspaceID uint64 `json:"workspace_id"`
	// IsFocused tell whether this window is currently focused.
	//
	// There can either be one focused window, or zero (e.g. when a layer-shell surface has focus).
	IsFocused bool `json:"is_focused"`
	// IsFloating tells whether this window is currently floating.
	//
	// If the window isn't floating, then it's in the tiling layout.
	IsFloating bool `json:"is_floating"`
	// IsUrgent tells whether this window requests your attention.
	IsUrgent bool `json:"is_urgent"`
	// Layout shows position- and size-related properties of the window.
	Layout WindowLayout `json:"layout"`
	// Matched tells if the window matches a rule defined by nirimgr rules.
	//
	// This is not a part of the Niri Window model.
	Matched bool
}

// WindowLayout shows the position- and size-related properties of a Window.
type WindowLayout struct {
	// PosInScrollingLayout is the location of a tiled window within a workspace:
	// (column index, tile index in column).
	//
	// The indices are 1-based, i.e. the leftmost column is at index 1 and the topmost tile in a column is at index 1.
	// This is consistent with Action::FocusColumn and Action::FocusWindowInColumn.
	PosInScrollingLayout []uint `json:"pos_in_scrolling_layout,omitempty"`
	// TileSize is the size of the tile this window is in, including decorations like borders.
	TileSize []float64 `json:"tile_size"`
	// WindowSize is the size of the window's visual geometry itself.
	//
	// Does not include niri decorations like borders.
	// Currently, Wayland top-level windows can only be integer-sized in logical pixels,
	// even though it doesn't necessarily align to physical pixels.
	WindowSize []int32 `json:"window_size"`
	// TilePosInWorkspaceView is the tile position within the current view of the workspace.
	//
	// This is the same "workspace view" as in gradients' relative-to in the niri config.
	TilePosInWorkspaceView []float64 `json:"tile_pos_in_workspace_view,omitempty"`
	// WindowOffsetInTile is the location of the window's visual geometry within its tile.
	//
	// This includes things like border sizes. For full-screened fixed-size windows this includes
	// the distance from the corner of the black backdrop to the corner of the (centered) window contents.
	WindowOffsetInTile []float64 `json:"window_offset_in_tile"`
}

// WindowSlice is a wrapper for windows.
type WindowSlice struct {
	Windows []*Window
}

// First returns the first window in the window slice.
func (ws WindowSlice) First() (*Window, error) {
	if len(ws.Windows) == 0 {
		return nil, errors.New("no windows matched given filter")
	}
	return ws.Windows[0], nil
}

// Cast Contains information of a screen cast.
type Cast struct {
	//  Stream ID of the screen cast that uniquely identifies it.
	StreamID uint64 `json:"stream_id"`
	// SessionID The Session ID of the screen cast.
	// A session can have multiple screen cast streams.
	// Then multiple Casts will have the same session_id. Though, usually there’s only one stream per session.
	// Do not confuse session_id with stream_id.
	SessionID uint64 `json:"session_id"`
	// Kind The kind of this screen cast.
	Kind string `json:"kind"`
	// Target The target being captured.
	Target CastTarget `json:"target"`
	// IsDynamicTarget Whether this is a Dynamic Cast Target screen cast.
	// Meaning that actions like SetDynamicCastWindow will act on this screen cast.
	// Keep in mind that the target can change even if this is false.
	IsDynamicTarget bool `json:"is_dynamic_target"`
	// IsActive Whether the cast is currently streaming frames.
	// This can be false for example when switching away to a different scene in OBS, which pauses the stream.
	IsActive bool `json:"is_active"`
	// Pid Process ID of the screen cast consumer, if known.
	// Currently, only wlr-screencopy screen casts can have a pid.
	Pid int32 `json:"pid"`
	// PwNodeID PipeWire node ID of the screen cast stream.
	// This is None for wlr-screencopy casts, and also for PipeWire casts before the node is created (when the cast is just starting up).
	PwNodeID uint32 `json:"pw_node_id"`
}

// CastTarget Target of a screen cast.
type CastTarget struct {
	// Nothing The target is not yet set, or was cleared.
	Nothing map[string]string
	// Output Casting an output.
	Output Output
	// Window Casting a window.
	Window Window
}
