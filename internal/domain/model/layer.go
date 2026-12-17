package model

// Layer is the layer-shell layer.
type Layer struct {
	// Background is the background layer.
	Background string `json:"Background,omitempty"`
	// Bottom is the bottom layer.
	Bottom string `json:"Bottom,omitempty"`
	// Top is the top layer.
	Top string `json:"Top,omitempty"`
	// Overlay is the overlay layer.
	Overlay string `json:"Overlay,omitempty"`
}

// LayerSurfaceKeyboardInteractivity is the keyboard interactivity modes for a layer-shell surface.
type LayerSurfaceKeyboardInteractivity struct {
	// None tells that the surface cannot receive keyboard focus.
	None string `json:"None,omitempty"`
	// Exclusive tells that the surface receives keyboard focus whenever possible.
	Exclusive string `json:"Exclusive,omitempty"`
	// OnDemand tells that the surface receives keyboard focus on demand, e.g. when clicked.
	OnDemand string `json:"OnDemand,omitempty"`
}

// LayerSurface is the layer-shell surface.
type LayerSurface struct {
	// Namespace is the namespace provided by the layer-shell client.
	Namespace string `json:"namespace"`
	// Output is the name of the output the surface is on.
	Output string `json:"output"`
	// Layer is the layer that the surface is on.
	Layer Layer `json:"layer"`
	// KeyboardInteractivity is the surface's keyboard interactivity mode.
	KeyboardInteractivity LayerSurfaceKeyboardInteractivity `json:"keyboard_interactivity"`
}
