package action

import (
	"testing"
)

func TestCloseWindow(t *testing.T) {
	a := CloseWindow{AName{"CloseWindow"}, 99}
	if a.GetName() != "CloseWindow" {
		t.Errorf("expected name CloseWindow, got %s", a.GetName())
	}
	if a.ID != 99 {
		t.Errorf("expected ID 99, got %d", a.ID)
	}
}

func TestFullscreenWindow(t *testing.T) {
	a := FullscreenWindow{AName{"FullscreenWindow"}, 77}
	if a.GetName() != "FullscreenWindow" {
		t.Errorf("expected name FullscreenWindow, got %s", a.GetName())
	}
	if a.ID != 77 {
		t.Errorf("expected ID 77, got %d", a.ID)
	}
}

func TestToggleWindowedFullscreen(t *testing.T) {
	a := ToggleWindowedFullscreen{AName{"ToggleWindowedFullscreen"}, 88}
	if a.GetName() != "ToggleWindowedFullscreen" {
		t.Errorf("expected name ToggleWindowedFullscreen, got %s", a.GetName())
	}
	if a.ID != 88 {
		t.Errorf("expected ID 88, got %d", a.ID)
	}
}

func TestFocusWindow(t *testing.T) {
	a := FocusWindow{AName{"FocusWindow"}, 123}
	if a.GetName() != "FocusWindow" {
		t.Errorf("expected name FocusWindow, got %s", a.GetName())
	}
	if a.ID != 123 {
		t.Errorf("expected ID 123, got %d", a.ID)
	}
}

func TestFocusWindowInColumn(t *testing.T) {
	a := FocusWindowInColumn{AName{"FocusWindowInColumn"}, 2}
	if a.GetName() != "FocusWindowInColumn" {
		t.Errorf("expected name FocusWindowInColumn, got %s", a.GetName())
	}
	if a.Index != 2 {
		t.Errorf("expected Index 2, got %d", a.Index)
	}
}
