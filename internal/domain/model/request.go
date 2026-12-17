package model

import "encoding/json"

// NiriRequest is the representation of a simple niri request.
//
// The request is sent to the socket as a string, e.g. "Windows" returns all the current windows.
type NiriRequest string

const (
	// Outputs lists connected outputs
	Outputs NiriRequest = "Outputs"
	// Workspaces lists workspaces
	Workspaces NiriRequest = "Workspaces"
	// Windows lists open windows
	Windows NiriRequest = "Windows"
	// Layers lists open layer-shell surfaces
	Layers NiriRequest = "Layers"
	// ListKeyboardLayouts lists the configured keyboard layouts
	ListKeyboardLayouts NiriRequest = "KeyboardLayouts"
	// FocusedOutput prints information about the focused output
	FocusedOutput NiriRequest = "FocusedOutput"
	// FocusedWindow prints information about the focused window
	FocusedWindow NiriRequest = "FocusedWindow"
	// PickWindow to pick a window with the mouse and print information about it. Not applicable to nirimgr.
	PickWindow NiriRequest = "PickWindow"
	// PickColor to pick a color from the screen with the mouse. Not applicable to nirimgr.
	PickColor NiriRequest = "PickColor"
	// RunAction performs an action
	RunAction NiriRequest = "Action"
	// ChangeOutput changes output configuration temporarily
	ChangeOutput NiriRequest = "Output"
	// EventStream starts continuously receiving events from the compositor
	EventStream NiriRequest = "EventStream"
	// Version prints the version of the running niri instance
	Version NiriRequest = "Version"
	// RequestError requests an error from the running niri instance
	RequestError NiriRequest = "RequestError"
	// OverviewState prints the overview state
	OverviewState NiriRequest = "OverviewState"
)

// Response contains the response from the Niri Socket.
type Response struct {
	Ok map[string]json.RawMessage `json:"Ok"`
}
