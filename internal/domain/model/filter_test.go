package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFilterWindowsChain(t *testing.T) {
	windows := []*Window{{ID: 1, AppID: "a"}, {ID: 2, AppID: "b"}, {ID: 3, AppID: "b"}}

	w, err := FilterWindowsChain(windows, func(w *Window) bool { return w.AppID == "b" }).First()
	assert.NoError(t, err)
	assert.Equal(t, uint64(2), w.ID)

	_, err = FilterWindowsChain(windows, func(w *Window) bool { return w.AppID == "c" }).First()
	assert.Error(t, err)
}

func TestFilterWindows_EmptyNotNil(t *testing.T) {
	w := FilterWindows(nil, func(*Window) bool { return true })
	assert.NotNil(t, w)
	assert.Empty(t, w)
}

func TestFilterWorkspacesChain(t *testing.T) {
	workspaces := []*Workspace{{ID: 1, IsFocused: false}, {ID: 2, IsFocused: true}}

	w, err := FilterWorkspacesChain(workspaces, func(w *Workspace) bool { return w.IsFocused }).First()
	assert.NoError(t, err)
	assert.Equal(t, uint64(2), w.ID)

	assert.Len(t, FilterWorkspaces(workspaces, func(*Workspace) bool { return true }), 2)
}

func TestFilterOutputsChain(t *testing.T) {
	outputs := []*Output{{Name: "DP-1"}, {Name: "HDMI-1"}}

	o, err := FilterOutputsChain(outputs, func(o *Output) bool { return o.Name == "HDMI-1" }).First()
	assert.NoError(t, err)
	assert.Equal(t, "HDMI-1", o.Name)

	_, err = FilterOutputsChain(outputs, func(*Output) bool { return false }).First()
	assert.Error(t, err)
}
