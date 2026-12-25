package action

// Actions operating on windows and columns (a column is a stack of windows).

// CloseWindow closes a window.
type CloseWindow struct {
	AName
	// ID the ID of the window to close. If omitted, uses the focused window.
	ID uint64 `json:"id"`
}

// FullscreenWindow toggles fullscreen on a window.
type FullscreenWindow struct {
	AName
	// ID the ID of the window to toggle. If omitted, uses the focused window.
	ID uint64 `json:"id"`
}

// ToggleWindowedFullscreen toggles windowed (fake) fullscreen on a window.
type ToggleWindowedFullscreen struct {
	AName
	// ID the ID of the window to toggle. If omitted, uses the focused window.
	ID uint64 `json:"id"`
}

// FocusWindow focuses a window by ID.
type FocusWindow struct {
	AName
	// ID the window ID to focus.
	ID uint64 `json:"id"`
}

// FocusWindowInColumn focuses a window in the focused column by index.
type FocusWindowInColumn struct {
	AName
	// Index the index of the window in the column. The index starts from 1 for the topmost window.
	Index uint8 `json:"index"`
}

// FocusWindowPrevious focuses the previously focused window.
type FocusWindowPrevious struct {
	AName
}

// FocusColumnLeft focuses the column to the left.
type FocusColumnLeft struct {
	AName
}

// FocusColumnRight focuses the column to the right.
type FocusColumnRight struct {
	AName
}

// FocusColumnFirst focuses the first column.
type FocusColumnFirst struct {
	AName
}

// FocusColumnLast focuses the last column.
type FocusColumnLast struct {
	AName
}

// FocusColumnRightOrFirst focuses the next column on the right, looping if at end.
type FocusColumnRightOrFirst struct {
	AName
}

// FocusColumnLeftOrLast focuses the next column on the left, looping if at start.
type FocusColumnLeftOrLast struct {
	AName
}

// FocusColumn focuses a column by index.
type FocusColumn struct {
	AName
	// Index the index of the column to focus. The index starts from 1 for the first column.
	Index uint `json:"index"`
}

// FocusWindowOrMonitorUp focuses the window or the monitor above.
type FocusWindowOrMonitorUp struct {
	AName
}

// FocusWindowOrMonitorDown focuses the window or the monitor below.
type FocusWindowOrMonitorDown struct {
	AName
}

// FocusColumnOrMonitorLeft focuses the column or monitor to the left.
type FocusColumnOrMonitorLeft struct {
	AName
}

// FocusColumnOrMonitorRight focuses the column or monitor to the right.
type FocusColumnOrMonitorRight struct {
	AName
}

// FocusWindowDown focuses the window below.
type FocusWindowDown struct {
	AName
}

// FocusWindowUp focuses the window above.
type FocusWindowUp struct {
	AName
}

// FocusWindowDownOrColumnLeft focuses the window below or the column to the left.
type FocusWindowDownOrColumnLeft struct {
	AName
}

// FocusWindowDownOrColumnRight focuses the window above or the column to the right.
type FocusWindowDownOrColumnRight struct {
	AName
}

// FocusWindowUpOrColumnLeft focuses the window above or the column to the left.
type FocusWindowUpOrColumnLeft struct {
	AName
}

// FocusWindowUpOrColumnRight focuses the window above or the column to the right.
type FocusWindowUpOrColumnRight struct {
	AName
}

// FocusWindowOrWorkspaceDown focuses the window or the workspace below.
type FocusWindowOrWorkspaceDown struct {
	AName
}

// FocusWindowOrWorkspaceUp focuses the window or the workspace above.
type FocusWindowOrWorkspaceUp struct {
	AName
}

// FocusWindowTop focuses the topmost window.
type FocusWindowTop struct {
	AName
}

// FocusWindowBottom focuses the bottommost window.
type FocusWindowBottom struct {
	AName
}

// FocusWindowDownOrTop focuses the window below or the topmost window.
type FocusWindowDownOrTop struct {
	AName
}

// FocusWindowUpOrBottom focuses the window above or the bottommost window.
type FocusWindowUpOrBottom struct {
	AName
}

// MoveColumnLeft moves the focused column to the left.
type MoveColumnLeft struct {
	AName
}

// MoveColumnRight moves the focused column to the right.
type MoveColumnRight struct {
	AName
}

// MoveColumnToFirst moves the focused column to the start of the workspace.
type MoveColumnToFirst struct {
	AName
}

// MoveColumnToLast moves the focused column to the end of the workspace.
type MoveColumnToLast struct {
	AName
}

// MoveColumnLeftOrToMonitorLeft moves the focused column to the left, or to the monitor to the left.
type MoveColumnLeftOrToMonitorLeft struct {
	AName
}

// MoveColumnRightOrToMonitorRight moves the focused column to the right, or to the monitor to the right.
type MoveColumnRightOrToMonitorRight struct {
	AName
}

// MoveColumnToIndex moves the focused column to a specific index on its workspace.
type MoveColumnToIndex struct {
	AName
	// Index is the new index for the column. The index starts from 1 for the first column.
	Index uint `json:"index"`
}

// MoveWindowDown moves the focused window down in a column.
type MoveWindowDown struct {
	AName
}

// MoveWindowUp moves the focused window up in a column.
type MoveWindowUp struct {
	AName
}

// MoveWindowDownOrToWorkspaceDown moves the focused window down in a column or the workspace below.
type MoveWindowDownOrToWorkspaceDown struct {
	AName
}

// MoveWindowUpOrToWorkspaceUp moves the focused window up in a column or to the workspace above.
type MoveWindowUpOrToWorkspaceUp struct {
	AName
}

// ConsumeOrExpelWindowLeft consumes or expels a window left.
type ConsumeOrExpelWindowLeft struct {
	AName
	// ID the ID of the window to consume or expel. If omitted, uses the focused window.
	ID uint64 `json:"id"`
}

// ConsumeOrExpelWindowRight consumes or expels a window right.
type ConsumeOrExpelWindowRight struct {
	AName
	// ID the ID of the window to consume or expel. If omitted, uses the focused window.
	ID uint64 `json:"id"`
}

// ConsumeWindowIntoColumn consumes the window to the right into the focused column.
type ConsumeWindowIntoColumn struct {
	AName
}

// ExpelWindowFromColumn expels the focused window from the column.
type ExpelWindowFromColumn struct {
	AName
}

// SwapWindowRight swaps the focused window with the one to the right.
type SwapWindowRight struct {
	AName
}

// SwapWindowLeft swaps the focused window with the one to the left.
type SwapWindowLeft struct {
	AName
}

// ToggleColumnTabbedDisplay toggles the focused column between normal and tabbed display.
type ToggleColumnTabbedDisplay struct {
	AName
}

// SetColumnDisplay sets the display mode of the focused column.
type SetColumnDisplay struct {
	AName
	// Display display mode to set.
	Display ColumnDisplay `json:"display"`
}

// CenterColumn centers the focused column on the screen.
type CenterColumn struct {
	AName
}

// CenterWindow centers a window on the screen.
type CenterWindow struct {
	AName
	// ID the ID of the window to center. If omitted, uses the focused window.
	ID uint64 `json:"id"`
}

// CenterVisibleColumns centers all fully visible columns on the screen.
type CenterVisibleColumns struct {
	AName
}

// SetWindowWidth changes the width of a window.
type SetWindowWidth struct {
	AName
	// ID the ID of the window to change the width for. If omitted, uses the focused window.
	ID uint64 `json:"id"`
	// Change tells how to change the width.
	Change SizeChange `json:"change"`
}

// SetWindowHeight changes the height of a window.
type SetWindowHeight struct {
	AName
	// ID the ID of the window to change the height for. If omitted, uses the focused window.
	ID uint64 `json:"id"`
	// Change tells how to change the height.
	Change SizeChange `json:"change"`
}

// ResetWindowHeight resets the height of a window back to automatic.
type ResetWindowHeight struct {
	AName
	// ID the ID of the window to reset the height for. If omitted, uses the focused window.
	ID uint64 `json:"id"`
}

// SwitchPresetColumnWidth switches between preset column widths.
type SwitchPresetColumnWidth struct {
	AName
}

// SwitchPresetColumnWidthBack switches between preset column widths backwards.
type SwitchPresetColumnWidthBack struct {
	AName
}

// SwitchPresetWindowWidth switches between preset window widths.
type SwitchPresetWindowWidth struct {
	AName
	// ID the ID of the window to switch the width for. If omitted, uses the focused window.
	ID uint64 `json:"id"`
}

// SwitchPresetWindowWidthBack switches between preset window widths backwards.
type SwitchPresetWindowWidthBack struct {
	AName
	// ID the ID of the window whose width to switch. If omitted, uses the focused window.
	ID uint64 `json:"id"`
}

// SwitchPresetWindowHeight switches between preset window heights.
type SwitchPresetWindowHeight struct {
	AName
	// ID the ID of the window to switch the height for. If omitted, uses the focused window.
	ID uint64 `json:"id"`
}

// SwitchPresetWindowHeightBack switches between preset window heights backwards.
type SwitchPresetWindowHeightBack struct {
	AName
	// ID the ID of the window whose height to switch. If omitted, uses the focused window.
	ID uint64 `json:"id"`
}

// MaximizeColumn toggles the maximized state of the focused column.
type MaximizeColumn struct {
	AName
}

// MaximizeWindowToEdges toggles the maximized-to-edges state of the focused window.
type MaximizeWindowToEdges struct {
	AName

	// ID of the window to maximize.
	ID uint64 `json:"id,omitempty"`
}

// SetColumnWidth changes the width of the focused column.
type SetColumnWidth struct {
	AName
	// Change tells how to change the width.
	Change SizeChange `json:"change"`
}

// ExpandColumnToAvailableWidth expands the focused column to space not taken up by other fully visible columns.
type ExpandColumnToAvailableWidth struct {
	AName
}

// ToggleWindowFloating toggles the focused window between floating and tiling layout.
type ToggleWindowFloating struct {
	AName
	// ID the ID of the window to toggle. If omitted, uses the focused window.
	ID uint64 `json:"id"`
}

// MoveWindowToFloating moves a window to the floating layout.
type MoveWindowToFloating struct {
	AName
	// ID the ID of the window to toggle. If omitted, uses the focused window.
	ID uint64 `json:"id"`
}

// MoveWindowToTiling moves a window to the tiling layout.
type MoveWindowToTiling struct {
	AName
	// ID the ID of the window to toggle. If omitted, uses the focused window.
	ID uint64 `json:"id"`
}

// FocusFloating switches focus to the floating layout.
type FocusFloating struct {
	AName
}

// FocusTiling switches focus to the tiling layout.
type FocusTiling struct {
	AName
}

// SwitchFocusBetweenFloatingAndTiling toggles the focus between floating and tiling layout.
type SwitchFocusBetweenFloatingAndTiling struct {
	AName
}

// MoveFloatingWindow moves a floating window or screen.
type MoveFloatingWindow struct {
	AName
	// ID the ID of the window to move. If omitted, uses the focused window.
	ID uint64 `json:"id"`
	// X tells how to change the x position.
	X PositionChange `json:"x"`
	// Y tells how to change the y position.
	Y PositionChange `json:"y"`
}

// ToggleWindowRuleOpacity toggles the opacity of a window.
type ToggleWindowRuleOpacity struct {
	AName
	// ID the ID of the window to toggle. If omitted, uses the focused window.
	ID uint64 `json:"id"`
}

// ToggleWindowUrgent toggles the urgent status of a window.
type ToggleWindowUrgent struct {
	AName
	// ID the ID of the window to toggle.
	ID uint64 `json:"id"`
}

// SetWindowUrgent sets the urgent status of a window.
type SetWindowUrgent struct {
	AName
	// ID the ID of the window to set urgent.
	ID uint64 `json:"id"`
}

// UnsetWindowUrgent unsets the urgent status of a window.
type UnsetWindowUrgent struct {
	AName
	// ID the ID of the window to unset urgent.
	ID uint64 `json:"id"`
}
