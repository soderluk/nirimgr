package model

// filter returns the items for which keep returns true.
//
// It always returns a non-nil slice, so callers can rely on len() and range.
func filter[T any](items []T, keep func(T) bool) []T {
	out := make([]T, 0)
	for _, item := range items {
		if keep(item) {
			out = append(out, item)
		}
	}

	return out
}

// FilterWindows returns a slice of window models depending on the filtering function.
func FilterWindows(windows []*Window, f func(*Window) bool) []*Window {
	return filter(windows, f)
}

// FilterWindowsChain is a chainable function, you can use .First() to get the first window in the slice.
func FilterWindowsChain(windows []*Window, f func(*Window) bool) WindowSlice {
	return WindowSlice{Windows: FilterWindows(windows, f)}
}

// FilterWorkspaces returns a slice of workspace models depending on the filtering function.
func FilterWorkspaces(workspaces []*Workspace, f func(*Workspace) bool) []*Workspace {
	return filter(workspaces, f)
}

// FilterWorkspacesChain is a chainable function, you can use .First() to get the first workspace in the slice.
func FilterWorkspacesChain(workspaces []*Workspace, f func(*Workspace) bool) WorkspaceSlice {
	return WorkspaceSlice{Workspaces: FilterWorkspaces(workspaces, f)}
}

// FilterOutputs returns a slice of output models depending on the filtering function.
func FilterOutputs(outputs []*Output, f func(*Output) bool) []*Output {
	return filter(outputs, f)
}

// FilterOutputsChain is a chainable function, you can use .First() to get the first output in the slice.
func FilterOutputsChain(outputs []*Output, f func(*Output) bool) OutputSlice {
	return OutputSlice{Outputs: FilterOutputs(outputs, f)}
}
