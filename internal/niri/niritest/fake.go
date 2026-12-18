// Package niritest provides an in-memory niri.Client for testing services.
package niritest

import (
	"github.com/soderluk/nirimgr/internal/domain/action"
	"github.com/soderluk/nirimgr/internal/domain/event"
	"github.com/soderluk/nirimgr/internal/domain/model"
	"github.com/soderluk/nirimgr/internal/niri"
)

// Fake is an in-memory niri.Client.
//
// The List* methods return the configured state, Send returns the configured
// reply for the request, and PerformAction records the actions it was given.
type Fake struct {
	Windows    []*model.Window
	Workspaces []*model.Workspace
	Outputs    []*model.Output
	Events     []event.Event
	// Replies are returned by Send, keyed by request.
	Replies map[model.NiriRequest][]byte
	// Err, if set, is returned by every method.
	Err error
	// ActionErr, if set, is returned by PerformAction.
	ActionErr error

	// Performed holds the actions passed to PerformAction, in order.
	Performed []action.Action
}

// Ensure Fake implements niri.Client.
var _ niri.Client = (*Fake)(nil)

// PerformAction records the action.
func (f *Fake) PerformAction(a action.Action) error {
	if f.Err != nil {
		return f.Err
	}
	f.Performed = append(f.Performed, a)
	return f.ActionErr
}

// Send returns the configured reply for the request, or nil.
func (f *Fake) Send(req model.NiriRequest) ([]byte, error) {
	return f.Replies[req], f.Err
}

// ListWindows returns the configured windows.
func (f *Fake) ListWindows() ([]*model.Window, error) {
	return f.Windows, f.Err
}

// ListWorkspaces returns the configured workspaces.
func (f *Fake) ListWorkspaces() ([]*model.Workspace, error) {
	return f.Workspaces, f.Err
}

// ListOutputs returns the configured outputs.
func (f *Fake) ListOutputs() ([]*model.Output, error) {
	return f.Outputs, f.Err
}

// EventStream returns a closed channel that yields the configured events.
func (f *Fake) EventStream() (<-chan event.Event, error) {
	if f.Err != nil {
		return nil, f.Err
	}
	ch := make(chan event.Event, len(f.Events))
	for _, e := range f.Events {
		ch <- e
	}
	close(ch)
	return ch, nil
}
