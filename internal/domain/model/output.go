package model

import "errors"

// Output is the connected output.
type Output struct {
	// Name is the name of the output.
	Name string `json:"name"`
	// Make is the textual description of the manufacturer.
	Make string `json:"make"`
	// Model is the textual description of the model.
	Model string `json:"model"`
	// Serial is the serial of the output, if known.
	Serial string `json:"serial"`
	// PhysicalSize is the physical width and height of the output in mm, if known.
	PhysicalSize []int `json:"physical_size"`
	// Modes is the available modes for the output.
	Modes []Mode `json:"modes"`
	// CurrentMode is the current mode. None if the output is disabled.
	CurrentMode int `json:"current_mode"`
	// VrrSupported tells whether the output supports variable refresh rate.
	VrrSupported bool `json:"vrr_supported"`
	// VrrEnabled tells whether the variable refresh rate is enabled on the output.
	VrrEnabled bool `json:"vrr_enabled"`
	// Logical is the logical output information. None if the output is not mapped to any logical output (e.g. if it's disabled).
	Logical LogicalOutput `json:"logical"`
}

// Mode is the output mode.
type Mode struct {
	// Width is the width in physical pixels.
	Width int `json:"width"`
	// Height is the height in physical pixels.
	Height int `json:"height"`
	// RefreshRate is the refresh rate in millihertz.
	RefreshRate int `json:"refresh_rate"`
	// IsPreferred tells whether this mode is preferred by the monitor.
	IsPreferred bool `json:"is_preferred"`
}

// LogicalOutput is the logical output in the compositor's coordinate space.
type LogicalOutput struct {
	// X is the logical x position.
	X int `json:"x"`
	// Y is the logical y position.
	Y int `json:"y"`
	// Width is the width in logical pixels.
	Width int `json:"width"`
	// Height is the height in logical pixels.
	Height int `json:"height"`
	// Scale is the scale factor.
	Scale float64 `json:"scale"`
	// Transform sets the transformation of the output.
	Transform string `json:"transform"`
}

// ConfiguredMode is the output mode as set in the config file.
type ConfiguredMode struct {
	// Width is the width in physical pixels.
	Width uint16 `json:"width"`
	// Height is the height in physical pixels.
	Height uint16 `json:"height"`
	// Refresh is the refresh rate.
	Refresh float64 `json:"refresh,omitempty"`
}

// ConfiguredPosition is the output position as set in the config file.
type ConfiguredPosition struct {
	// X is the logical x position.
	X int32 `json:"x"`
	// Y is the logical y position.
	Y int32 `json:"y"`
}

// ModeToSet is the output mode to set.
type ModeToSet struct {
	// Automatic tells that niri will pick the mode automatically.
	Automatic string `json:"Automatic,omitempty"`
	// Specific tells that niri should pick a specific mode.
	Specific ConfiguredMode `json:"Specific,omitempty"`
}

// PositionToSet is the output position to set.
type PositionToSet struct {
	// Automatic tells niri to position the output automatically.
	Automatic string `json:"Automatic,omitempty"`
	// Specific tells niri to use a specific position.
	Specific ConfiguredPosition `json:"Specific,omitempty"`
}

// ScaleToSet is the output scale to set.
type ScaleToSet struct {
	// Automatic tells niri to pick the scale automatically.
	Automatic string `json:"Automatic,omitempty"`
	// Specific tells niri to set a specific scale.
	Specific float64 `json:"Specific,omitempty"`
}

// VrrToSet is the output variable refresh rate to set.
type VrrToSet struct {
	// Vrr tells whether to enable variable refresh rate or not.
	Vrr bool `json:"vrr"`
	// OnDemand tells to only enable when the output shows a window matching the variable-refresh-rate window rule.
	OnDemand bool `json:"on_demand"`
}

// Transform is the output transformation, which goes counter-clockwise.
type Transform struct {
	// Normal is untransformed.
	Normal string `json:"Normal,omitempty"`
	// Rotate90 is rotated by 90 deg.
	Rotate90 string `json:"_90,omitempty"`
	// Rotate180 is rotated by 180 deg.
	Rotate180 string `json:"_180,omitempty"`
	// Rotate270 is rotated by 270 deg.
	Rotate270 string `json:"_270,omitempty"`
	// Flipped is flipped horizontally.
	Flipped string `json:"Flipped,omitempty"`
	// Flipped90 is rotated by 90 deg and flipped horizontally.
	Flipped90 string `json:"Flipped90,omitempty"`
	// Flipped180 is flipped vertically.
	Flipped180 string `json:"Flipped180,omitempty"`
	// Flipped270 is rotated by 270 deg and flipped horizontally.
	Flipped270 string `json:"Flipped270,omitempty"`
}

// OutputAction is the output actions that niri can perform.
type OutputAction struct {
	// Off tells niri to turn off the output.
	Off string `json:"Off,omitempty"`
	// On tells niri to turn on the output.
	On string `json:"On,omitempty"`
	// Mode tells niri which output mode to set.
	Mode struct {
		// Mode is the mode to set, or "auto" for automatic selection.
		//
		// Run niri msg outputs to see the available modes.
		Mode ModeToSet `json:"mode"`
	} `json:"Mode"`
	// Scale tells niri which output scale to set.
	Scale struct {
		// Scale is the scale factor to set, or "auto" for automatic selection.
		Scale ScaleToSet `json:"scale"`
	} `json:"Scale"`
	// Transform tells niri which output transform to set.
	Transform struct {
		// Transform is the transform to set, counter-clockwise.
		Transform Transform `json:"transform"`
	} `json:"Transform"`
	// Position tells niri which output position to set.
	Position struct {
		// Position is the position to set, or "auto" for automatic selection.
		Position PositionToSet `json:"position"`
	} `json:"Position"`
	// Vrr tells niri which variable refresh rate to set.
	Vrr struct {
		// Vrr is the variable refresh rate mode to set.
		Vrr VrrToSet `json:"vrr"`
	} `json:"Vrr"`
}

// OutputConfigChanged is the output configuration change result.
type OutputConfigChanged struct {
	// Applied tells if the target output was connected and the change was applied.
	Applied string `json:"Applied"`
	// OutputWasMissing tells if the target output was not found, the change will be applied when it's connected.
	OutputWasMissing string `json:"OutputWasMissing"`
}

// OutputSlice is a wrapper for outputs.
type OutputSlice struct {
	Outputs []*Output
}

// First returns the first output in the output slice.
func (o OutputSlice) First() (*Output, error) {
	if len(o.Outputs) == 0 {
		return nil, errors.New("no outputs matched given filter")
	}
	return o.Outputs[0], nil
}

// PickedColor is the color picked from the screen.
type PickedColor struct {
	// RGB is the color values as red, green, blue, each ranging from 0.0 to 1.0.
	RGB float64 `json:"rgb"`
}
