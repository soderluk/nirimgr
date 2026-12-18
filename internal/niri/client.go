// Package niri provides the client for the niri IPC socket.
package niri

import (
	"github.com/soderluk/nirimgr/internal/connection"
	"github.com/soderluk/nirimgr/internal/domain/action"
	"github.com/soderluk/nirimgr/internal/domain/event"
)

// Client is the interface to the niri IPC socket.
//
// NOTE: This only covers what the event handler needs for now; it is
// extended (and the socket implementation moved here) in Step 5.
type Client interface {
	PerformAction(a action.Action) bool
	EventStream() (<-chan event.Event, error)
}

// SocketClient implements Client on top of the niri unix socket.
type SocketClient struct{}

// NewSocketClient returns a new SocketClient.
func NewSocketClient() *SocketClient {
	return &SocketClient{}
}

// PerformAction performs the given action on the niri socket.
func (c *SocketClient) PerformAction(a action.Action) bool {
	return connection.PerformAction(a)
}
