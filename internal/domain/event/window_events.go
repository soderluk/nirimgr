package event

import (
	"encoding/json"

	"github.com/soderluk/nirimgr/internal/domain/model"
)

// WindowsChanged when the window configuration has changed.
type WindowsChanged struct {
	EName
	// Windows contains the new window configuration.
	//
	// This configuration completely replaces the previous configuration. If any windows
	// are missing from here, then they were closed.
	Windows []*model.Window `json:"windows"`
}

// WindowOpenedOrChanged when a new toplevel window was opened, or an existing toplevel window changed.
type WindowOpenedOrChanged struct {
	EName
	// Window contains the new or updated window.
	//
	// If the window is focused, all other windows are no longer focused.
	Window *model.Window `json:"window"`
}

// WindowClosed when a toplevel window was closed.
type WindowClosed struct {
	EName
	// ID the ID of the removed window.
	ID uint64 `json:"id"`
}

// GetPossibleKeys extracts the window ID from this event.
func (w WindowClosed) GetPossibleKeys() model.PossibleKeys {
	return model.PossibleKeys{
		ID:       w.ID,
		WindowID: w.ID,
	}
}

// WindowFocusChanged when a window focus changed.
//
// All other windows are no longer focused.
type WindowFocusChanged struct {
	EName
	// ID the ID of the newly focused window, or omitted if no window is now focused.
	ID uint64 `json:"id"`
}

// GetPossibleKeys extracts the window ID from this event.
func (w WindowFocusChanged) GetPossibleKeys() model.PossibleKeys {
	return model.PossibleKeys{
		ID:       w.ID,
		WindowID: w.ID,
	}
}

// WindowUrgencyChanged when a window urgency changed.
type WindowUrgencyChanged struct {
	EName
	// ID the ID of the window.
	ID uint64 `json:"id"`
	// Urgent the new urgency state of the window.
	Urgent bool `json:"urgent"`
}

// GetPossibleKeys extracts the window ID from this event.
func (w WindowUrgencyChanged) GetPossibleKeys() model.PossibleKeys {
	return model.PossibleKeys{
		ID:       w.ID,
		WindowID: w.ID,
	}
}

// WindowLayoutChange represents the tuple for changes in the WindowLayoutsChanged event.
type WindowLayoutChange struct {
	// WindowID the window id in the layout change.
	WindowID uint64
	// Layout the layout of the window.
	Layout model.WindowLayout
}

// UnmarshalJSON custom unmarshal method to handle tuples.
func (w *WindowLayoutChange) UnmarshalJSON(data []byte) error {
	var arr [2]json.RawMessage
	if err := json.Unmarshal(data, &arr); err != nil {
		return err
	}
	if err := json.Unmarshal(arr[0], &w.WindowID); err != nil {
		return err
	}
	if err := json.Unmarshal(arr[1], &w.Layout); err != nil {
		return err
	}

	return nil
}

// WindowLayoutsChanged when the layout of one or more windows has changed.
type WindowLayoutsChanged struct {
	EName
	// Pairs consisting of a window id and new layout information for the window.
	Changes []WindowLayoutChange `json:"changes"`
}

// Timestamp is a moment in time
type Timestamp struct {
	// Secs is the number of whole seconds.
	Secs uint64 `json:"secs,omitempty"`
	// Nanos is the fractional part of the timestamp in nanoseconds.
	Nanos uint32 `json:"nanos,omitempty"`
}

// WindowFocusTimestampChanged when the window focus timestamp changed.
//
// This event is separate from WindowFocusChanged because the focus timestamp only updates after some
// debounce time so that quick window switching doesn't mark intermediate windows as recently focused.
type WindowFocusTimestampChanged struct {
	EName
	// Id is the window ID.
	ID uint64 `json:"id"`
	// FocusTimestamp is the new focus timestamp.
	FocusTimestamp Timestamp `json:"focus_timestamp"`
}

// GetPossibleKeys extracts the window ID from this event.
func (w WindowFocusTimestampChanged) GetPossibleKeys() model.PossibleKeys {
	return model.PossibleKeys{
		ID:       w.ID,
		WindowID: w.ID,
	}
}
