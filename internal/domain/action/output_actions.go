package action

// Actions operating on outputs (monitors).

// PowerOffMonitors powers off all monitors via DPMS.
type PowerOffMonitors struct {
	AName
}

// PowerOnMonitors powers on all monitors via DPMS.
type PowerOnMonitors struct {
	AName
}

// FocusMonitorLeft focuses the monitor to the left.
type FocusMonitorLeft struct {
	AName
}

// FocusMonitorRight focuses the monitor to the right.
type FocusMonitorRight struct {
	AName
}

// FocusMonitorDown focuses the monitor below.
type FocusMonitorDown struct {
	AName
}

// FocusMonitorUp focuses the monitor above.
type FocusMonitorUp struct {
	AName
}

// FocusMonitorPrevious focuses the previous monitor.
type FocusMonitorPrevious struct {
	AName
}

// FocusMonitorNext focuses the next monitor.
type FocusMonitorNext struct {
	AName
}

// FocusMonitor focuses a monitor by name.
type FocusMonitor struct {
	AName
	// Output the name of the output to focus.
	Output string `json:"output"`
}

// MoveWindowToMonitorLeft moves the focused window to the monitor to the left.
type MoveWindowToMonitorLeft struct {
	AName
}

// MoveWindowToMonitorRight moves the focused window to the monitor to the right.
type MoveWindowToMonitorRight struct {
	AName
}

// MoveWindowToMonitorDown moves the focused window to the monitor below.
type MoveWindowToMonitorDown struct {
	AName
}

// MoveWindowToMonitorUp moves the focused window to the monitor above.
type MoveWindowToMonitorUp struct {
	AName
}

// MoveWindowToMonitorPrevious moves the focused window to the previous monitor.
type MoveWindowToMonitorPrevious struct {
	AName
}

// MoveWindowToMonitorNext moves the focused window to the next monitor.
type MoveWindowToMonitorNext struct {
	AName
}

// MoveWindowToMonitor moves a window to a specific monitor.
type MoveWindowToMonitor struct {
	AName
	// ID the ID of the window to move. If omitted, uses the focused window.
	ID uint64 `json:"id"`
	// Output the target output name.
	Output string `json:"output"`
}

// MoveColumnToMonitorLeft moves the focused column to the monitor to the left.
type MoveColumnToMonitorLeft struct {
	AName
}

// MoveColumnToMonitorRight moves the focused column to the monitor to the right.
type MoveColumnToMonitorRight struct {
	AName
}

// MoveColumnToMonitorDown moves the focused column to the monitor below.
type MoveColumnToMonitorDown struct {
	AName
}

// MoveColumnToMonitorUp moves the focused column to the monitor above.
type MoveColumnToMonitorUp struct {
	AName
}

// MoveColumnToMonitorPrevious moves the focused column to the previous monitor.
type MoveColumnToMonitorPrevious struct {
	AName
}

// MoveColumnToMonitorNext moves the focused column to the next monitor.
type MoveColumnToMonitorNext struct {
	AName
}

// MoveColumnToMonitor moves the focused column to a specific monitor.
type MoveColumnToMonitor struct {
	AName
	// Output the target output name.
	Output string `json:"output"`
}

// MoveWorkspaceToMonitorLeft moves the focused workspace to the monitor to the left.
type MoveWorkspaceToMonitorLeft struct {
	AName
}

// MoveWorkspaceToMonitorRight moves the focused workspace to the monitor to the right.
type MoveWorkspaceToMonitorRight struct {
	AName
}

// MoveWorkspaceToMonitorDown moves the focused workspace to the monitor below.
type MoveWorkspaceToMonitorDown struct {
	AName
}

// MoveWorkspaceToMonitorUp moves the focused workspace to the monitor above.
type MoveWorkspaceToMonitorUp struct {
	AName
}

// MoveWorkspaceToMonitorPrevious moves the focused workspace to the previous monitor.
type MoveWorkspaceToMonitorPrevious struct {
	AName
}

// MoveWorkspaceToMonitorNext moves the focused workspace to the next monitor.
type MoveWorkspaceToMonitorNext struct {
	AName
}

// MoveWorkspaceToMonitor moves a workspace to a specific monitor.
type MoveWorkspaceToMonitor struct {
	AName
	// Output the target output name.
	Output string `json:"output"`
	// Reference the reference (id, index or name) of the workspace to move. If omitted, uses the focused workspace.
	Reference WorkspaceReferenceArg `json:"reference"`
}
