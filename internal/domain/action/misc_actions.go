package action

// Miscellaneous actions: session, spawning, screenshots, casting, debug and overview.

// Quit exits niri.
type Quit struct {
	AName
	// SkipConfirmation skips the "Press Enter to confirm" prompt.
	SkipConfirmation bool `json:"skip_confirmation"`
}

// Spawn spawns a command.
type Spawn struct {
	AName
	// Command the command to spawn.
	Command []string `json:"command"`
}

// SpawnSh spawns a command through the shell.
type SpawnSh struct {
	AName
	// Command the command to run
	Command string `json:"command"`
}

// DoScreenTransition does a screen transition.
type DoScreenTransition struct {
	AName
	// DelayMs the delay in ms for the screen to freeze before starting the transition.
	DelayMs uint16 `json:"delay_ms"`
}

// Screenshot opens the screenshot UI.
type Screenshot struct {
	AName
	// ShowPointer whether to show the pointer by default in the screenshot UI.
	ShowPointer bool `json:"show_pointer"`
}

// ScreenshotScreen screenshots the focused screen.
type ScreenshotScreen struct {
	AName
	// WriteToDisk writes the screenshot to disk in addition to putting it in the clipboard.
	WriteToDisk bool `json:"write_to_disk"`
	// ShowPointer whether to include the mouse pointer in the screenshot or not.
	ShowPointer bool `json:"show_pointer"`
}

// ScreenshotWindow screenshots a window.
type ScreenshotWindow struct {
	AName
	// ID the ID of the window to screenshot.
	ID uint64 `json:"id"`
	// WriteToDisk writes the screenshot to disk in addition to putting it in the clipboard.
	WriteToDisk bool `json:"write_to_disk"`
}

// ToggleKeyboardShortcutsInhibit enables or disables the keyboard shortcuts inhibitor (if any) for the focused surface.
type ToggleKeyboardShortcutsInhibit struct {
	AName
}

// LoadConfigFile reloads the config file.
//
// Can be useful for scripts changing the config file, to avoid
// waiting the small duration for niri's config file watcher to
// notice the changes.
type LoadConfigFile struct {
	AName
}

// SwitchLayout switches between keyboard layouts.
type SwitchLayout struct {
	AName
	// Layout the layout to switch to.
	Layout LayoutSwitchTarget `json:"layout"`
}

// ShowHotkeyOverlay shows the hotkey overlay.
type ShowHotkeyOverlay struct {
	AName
}

// ToggleDebugTint toggles a debug tint on windows.
type ToggleDebugTint struct {
	AName
}

// DebugToggleOpaqueRegions toggles visualization of render element opaque regions.
type DebugToggleOpaqueRegions struct {
	AName
}

// DebugToggleDamage toggles visualization of output damage.
type DebugToggleDamage struct {
	AName
}

// SetDynamicCastWindow sets the dynamic cast target to a window.
type SetDynamicCastWindow struct {
	AName
	// ID the ID of the window to target. If omitted, uses the focused window.
	ID uint64 `json:"id"`
}

// SetDynamicCastMonitor sets the dynamic cast target to a monitor.
type SetDynamicCastMonitor struct {
	AName
	// Output the name of the output to target. If omitted, uses the focused output.
	Output string `json:"output"`
}

// StopCast Stop a PipeWire screen cast.
// wlr-screencopy screen casts cannot currently be stopped via IPC.
type StopCast struct {
	AName
	// SessionID Session ID of the screen cast to stop.
	// If the session has multiple screen cast streams, this will stop all of them.
	SessionID uint64 `json:"session_id"`
}

// ClearDynamicCastTarget clears the dynamic cast target, making it show nothing.
type ClearDynamicCastTarget struct {
	AName
}

// ToggleOverview toggles the overview.
type ToggleOverview struct {
	AName
}

// OpenOverview open the overview.
type OpenOverview struct {
	AName
}

// CloseOverview closes the overview.
type CloseOverview struct {
	AName
}
