package model

// KeyboardLayouts is the configured keyboard layouts.
type KeyboardLayouts struct {
	// Names is the XKB names of the configured layouts.
	Names []string `json:"names"`
	// CurrentIdx is the index of the currently active layout in Names.
	CurrentIdx uint8 `json:"current_idx"`
}
