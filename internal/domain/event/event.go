// Package event defines the events emitted by the niri event stream.
//
// If more events are added in Niri, we must define them here, and add them to the registry.
package event

import "github.com/soderluk/nirimgr/internal/domain/model"

// Event defines the "base" interface for all the events.
//
// NOTE: We have to use GetName, since the field is called Name.
type Event interface {
	GetName() string
	GetPossibleKeys() model.PossibleKeys
}

// EName defines the name of the event.
type EName struct {
	Name string
}

// GetName returns the event name.
func (e EName) GetName() string {
	return e.Name
}

// GetPossibleKeys extracts relevant IDs and fields from any event.
// This is a default implementation that should work for most events.
func (e EName) GetPossibleKeys() model.PossibleKeys {
	// This default implementation returns empty keys since EName itself has no useful fields
	// Individual event types can override this method if they have specific fields to extract
	return model.PossibleKeys{}
}
