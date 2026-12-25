package action

// Actions operating on workspaces.

// FocusWorkspaceDown focuses the workspace below.
type FocusWorkspaceDown struct {
	AName
}

// FocusWorkspaceUp focuses the workspace above.
type FocusWorkspaceUp struct {
	AName
}

// FocusWorkspace focuses a workspace by reference (id, index or name).
type FocusWorkspace struct {
	AName
	// Reference the reference (id, index or name) of the workspace to focus.
	Reference WorkspaceReferenceArg `json:"reference"`
}

// FocusWorkspacePrevious focuses the previous workspace.
type FocusWorkspacePrevious struct {
	AName
}

// MoveWindowToWorkspaceDown moves the focused window to the workspace below.
type MoveWindowToWorkspaceDown struct {
	AName
}

// MoveWindowToWorkspaceUp moves the focused window to the workspace above.
type MoveWindowToWorkspaceUp struct {
	AName
}

// MoveWindowToWorkspace moves a window to a workspace.
type MoveWindowToWorkspace struct {
	AName
	// WindowID the ID of the window to move. If omitted, uses the focused window.
	WindowID uint64 `json:"window_id"`
	// Reference the reference (id, index or name) of the workspace to move the window to.
	Reference WorkspaceReferenceArg `json:"reference"`
	// Focus follows the moved window.
	//
	// If true (default) and the window to move is focused, the focus will follow the window to the new workspace.
	// If false, the focus will remain on the original workspace.
	Focus bool `json:"focus"`
}

// MoveColumnToWorkspaceDown moves the focused column to the workspace below.
type MoveColumnToWorkspaceDown struct {
	AName
	// Focus follows the target workspace.
	//
	// If true (default), the focus will follow the column to the new workspace.
	// If false, the focus will remain on the original workspace.
	Focus bool `json:"focus"`
}

// MoveColumnToWorkspaceUp moves the focused column to the workspace above.
type MoveColumnToWorkspaceUp struct {
	AName
	// Focus follows the target workspace.
	//
	// If true (default), the focus will follow the column to the new workspace.
	// If false, the focus will remain on the original workspace.
	Focus bool `json:"focus"`
}

// MoveColumnToWorkspace moves the focused column to a workspace by reference (id, index or name).
type MoveColumnToWorkspace struct {
	AName
	// Reference the reference (id, index or name) of the workspace to move the column to.
	Reference WorkspaceReferenceArg `json:"reference"`
	// Focus follows the target workspace.
	//
	// If true (default), the focus will follow the column to the new workspace.
	// If false, the focus will remain on the original workspace.
	Focus bool `json:"focus"`
}

// MoveWorkspaceDown moves the focused workspace below.
type MoveWorkspaceDown struct {
	AName
}

// MoveWorkspaceUp moves the focused workspace above.
type MoveWorkspaceUp struct {
	AName
}

// MoveWorkspaceToIndex moves the focused workspace to a specific index on its monitor.
type MoveWorkspaceToIndex struct {
	AName
	// Index the new index for the workspace.
	Index uint `json:"index"`
	// Reference the reference (id, index or name) of the workspace to move. If omitted, uses the focused workspace.
	Reference WorkspaceReferenceArg `json:"reference"`
}

// SetWorkspaceName sets the name of a workspace.
type SetWorkspaceName struct {
	AName
	// Name the new name of the workspace.
	Name string `json:"name"`
	// Workspace the reference (id, index or name) of the workspace to name. If omitted, uses the focused workspace.
	Workspace WorkspaceReferenceArg `json:"workspace"`
}

// UnsetWorkspaceName unsets the name of a workspace.
type UnsetWorkspaceName struct {
	AName
	// Reference the reference (id, index or name) of the workspace to unname. If omitted, uses the focused workspace.
	Reference WorkspaceReferenceArg `json:"reference"`
}
