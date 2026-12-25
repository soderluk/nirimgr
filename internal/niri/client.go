// Package niri provides the client for the niri IPC socket.
//
// We connect to the socket given in NIRI_SOCKET and perform actions and requests on it.
// Actions are the same as `niri msg action <ACTION>`, where <ACTION> is the PascalCase of the
// dashed niri action, e.g. move-window-to-floating -> MoveWindowToFloating etc.
// Requests are the simple requests, e.g. `niri msg <REQUEST>`, where <REQUEST> is one of the
// niri requests to the socket, e.g. niri msg outputs -> Outputs.
// This is heavily inspired by https://github.com/probeldev/niri-float-sticky
package niri

import (
	"github.com/soderluk/nirimgr/internal/domain/action"
	"github.com/soderluk/nirimgr/internal/domain/event"
	"github.com/soderluk/nirimgr/internal/domain/model"
)

// Client is the interface to the niri IPC socket.
//
// Services depend on this interface instead of the socket, so they can be tested with a fake.
type Client interface {
	// PerformAction performs the given action.
	PerformAction(a action.Action) error
	// Send sends the request and returns the JSON payload of the reply for that request.
	Send(req model.NiriRequest) ([]byte, error)
	// ListWindows returns the current windows.
	ListWindows() ([]*model.Window, error)
	// ListWorkspaces returns the current workspaces.
	ListWorkspaces() ([]*model.Workspace, error)
	// ListOutputs returns the current outputs, sorted by name.
	ListOutputs() ([]*model.Output, error)
	// EventStream returns a channel of events from the niri event stream.
	EventStream() (<-chan event.Event, error)
}

// Ensure SocketClient implements Client.
var _ Client = (*SocketClient)(nil)
