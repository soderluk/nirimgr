package event

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"

	"github.com/soderluk/nirimgr/internal/common"
)

// Get returns the factory for the event with the given name.
func Get(name string) (func() Event, bool) {
	factory, ok := registry[name]
	return factory, ok
}

// List returns the names of all registered events, sorted alphabetically.
func List() []string {
	names := make([]string, 0, len(registry))
	for name := range registry {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// FromRegistry returns the populated event from the registry by given name.
func FromRegistry(name string, data []byte) Event {
	factory, ok := Get(name)
	if !ok {
		slog.Error("Could not get event model for event", "name", name)
		return nil
	}
	ev := factory()
	if err := json.Unmarshal(data, ev); err != nil {
		slog.Error("Could not unmarshal event", "name", name, "error", err.Error())
		return nil
	}
	return ev
}

// ParseEvent parses the given event into it's struct.
//
// Returns the name, event, error. The name is the name of the event, event is the populated struct.
func ParseEvent(raw map[string]json.RawMessage) (string, Event, error) {
	for name, data := range raw {
		ev := FromRegistry(name, data)
		if ev == nil {
			continue
		}
		slog.Debug("Parsed event into", "model", common.Repr(ev))
		return name, ev, nil
	}
	return "", nil, fmt.Errorf("no event found")
}

// registry contains all the events Niri currently sends.
//
// The key needs to be the event name, and it should return the correct event model, and set
// its EName embedded struct. If you know of a better way to handle this, please let me know.
var registry = map[string]func() Event{
	"CastsChanged":                 func() Event { return &CastsChanged{EName: EName{Name: "CastsChanged"}} },
	"CastStartedOrChanged":         func() Event { return &CastStartedOrChanged{EName: EName{Name: "CastStartedOrChanged"}} },
	"CastStopped":                  func() Event { return &CastStopped{EName: EName{Name: "CastStopped"}} },
	"ConfigLoaded":                 func() Event { return &ConfigLoaded{EName: EName{Name: "ConfigLoaded"}} },
	"KeyboardLayoutSwitched":       func() Event { return &KeyboardLayoutSwitched{EName: EName{Name: "KeyboardLayoutSwitched"}} },
	"KeyboardLayoutsChanged":       func() Event { return &KeyboardLayoutsChanged{EName: EName{Name: "KeyboardLayoutsChanged"}} },
	"OverviewOpenedOrClosed":       func() Event { return &OverviewOpenedOrClosed{EName: EName{Name: "OverviewOpenedOrClosed"}} },
	"ScreenshotCaptured":           func() Event { return &ScreenshotCaptured{EName: EName{Name: "ScreenshotCaptured"}} },
	"WindowClosed":                 func() Event { return &WindowClosed{EName: EName{Name: "WindowClosed"}} },
	"WindowFocusChanged":           func() Event { return &WindowFocusChanged{EName: EName{Name: "WindowFocusChanged"}} },
	"WindowFocusTimestampChanged":  func() Event { return &WindowFocusTimestampChanged{EName: EName{Name: "WindowFocusTimestampChanged"}} },
	"WindowLayoutsChanged":         func() Event { return &WindowLayoutsChanged{EName: EName{Name: "WindowLayoutsChanged"}} },
	"WindowOpenedOrChanged":        func() Event { return &WindowOpenedOrChanged{EName: EName{Name: "WindowOpenedOrChanged"}} },
	"WindowUrgencyChanged":         func() Event { return &WindowUrgencyChanged{EName: EName{Name: "WindowUrgencyChanged"}} },
	"WindowsChanged":               func() Event { return &WindowsChanged{EName: EName{Name: "WindowsChanged"}} },
	"WorkspaceActivated":           func() Event { return &WorkspaceActivated{EName: EName{Name: "WorkspaceActivated"}} },
	"WorkspaceActiveWindowChanged": func() Event { return &WorkspaceActiveWindowChanged{EName: EName{Name: "WorkspaceActiveWindowChanged"}} },
	"WorkspaceUrgencyChanged":      func() Event { return &WorkspaceUrgencyChanged{EName: EName{Name: "WorkspaceUrgencyChanged"}} },
	"WorkspacesChanged":            func() Event { return &WorkspacesChanged{EName: EName{Name: "WorkspacesChanged"}} },
}
