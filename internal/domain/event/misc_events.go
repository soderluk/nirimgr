package event

import "github.com/soderluk/nirimgr/internal/domain/model"

// CastsChanged The screen casts have changed.
type CastsChanged struct {
	EName
	// Casts contains the new screen cast information.
	// This configuration completely replaces the previous configuration. I.e. if any casts are missing from here, then they were stopped.
	Casts []model.Cast `json:"casts"`
}

// CastStartedOrChanged A screen cast started, or an existing cast changed.
type CastStartedOrChanged struct {
	EName
	// Cast contains the cast that started or changed.
	Cast model.Cast `json:"cast"`
}

// CastStopped A screen cast stopped.
type CastStopped struct {
	EName
	// StreamID Stream ID of the stopped screen cast.
	StreamID uint64 `json:"stream_id"`
}

// KeyboardLayoutsChanged when the configured keyboard layouts have changed.
type KeyboardLayoutsChanged struct {
	EName
	// KeyboardLayouts contains the new keyboard layout configuration.
	KeyboardLayouts model.KeyboardLayouts `json:"keyboard_layouts"`
}

// KeyboardLayoutSwitched when the keyboard layout switched.
type KeyboardLayoutSwitched struct {
	EName
	// Idx contains the index of the newly active layout.
	Idx uint8 `json:"idx"`
}

// GetPossibleKeys extracts the layout index from this event.
func (k KeyboardLayoutSwitched) GetPossibleKeys() model.PossibleKeys {
	return model.PossibleKeys{
		Index: k.Idx,
	}
}

// OverviewOpenedOrClosed when the overview was opened or closed.
type OverviewOpenedOrClosed struct {
	EName
	// IsOpen contains the new state of the overview.
	IsOpen bool `json:"is_open"`
}

// ConfigLoaded when the configuration was reloaded
//
// This will always be received when connecting to the event stream,
// indicating the last config load attempt
type ConfigLoaded struct {
	EName
	// Failed indicates that the configuration couldn't be reloaded.
	//
	// This can happen e.g. when the config validation
	// fails.
	Failed bool `json:"failed"`
}

// ScreenshotCaptured when a screenshot was captured.
type ScreenshotCaptured struct {
	EName
	// Path indicates the file path where the screenshot was saved, if it was written to disk.
	//
	// If None, the screenshot was wither only copied to the clipboard, or the path couldn't be
	// converted to a String (e.g. contained invalid UTF-8 bytes).
	Path string `json:"path,omitempty"`
}
