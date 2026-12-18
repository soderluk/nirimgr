package action

import (
	"testing"
)

func TestSpawn(t *testing.T) {
	cmd := []string{"ls", "-l"}
	a := Spawn{AName{"Spawn"}, cmd}
	if a.GetName() != "Spawn" {
		t.Errorf("expected name Spawn, got %s", a.GetName())
	}
	if len(a.Command) != 2 || a.Command[0] != "ls" || a.Command[1] != "-l" {
		t.Errorf("unexpected command: %v", a.Command)
	}
}

func TestDoScreenTransition(t *testing.T) {
	a := DoScreenTransition{AName{"DoScreenTransition"}, 100}
	if a.GetName() != "DoScreenTransition" {
		t.Errorf("expected name DoScreenTransition, got %s", a.GetName())
	}
	if a.DelayMs != 100 {
		t.Errorf("expected DelayMs 100, got %d", a.DelayMs)
	}
}

func TestScreenshot(t *testing.T) {
	a := Screenshot{AName{"Screenshot"}, true}
	if a.GetName() != "Screenshot" {
		t.Errorf("expected name Screenshot, got %s", a.GetName())
	}
	if !a.ShowPointer {
		t.Errorf("expected ShowPointer true")
	}
}

func TestScreenshotScreen(t *testing.T) {
	a := ScreenshotScreen{AName{"ScreenshotScreen"}, true, false}
	if a.GetName() != "ScreenshotScreen" {
		t.Errorf("expected name ScreenshotScreen, got %s", a.GetName())
	}
	if !a.WriteToDisk {
		t.Errorf("expected WriteToDisk true")
	}
	if a.ShowPointer {
		t.Errorf("expected ShowPointer false")
	}
}

func TestScreenshotWindow(t *testing.T) {
	a := ScreenshotWindow{AName{"ScreenshotWindow"}, 42, true}
	if a.GetName() != "ScreenshotWindow" {
		t.Errorf("expected name ScreenshotWindow, got %s", a.GetName())
	}
	if a.ID != 42 {
		t.Errorf("expected ID 42, got %d", a.ID)
	}
	if !a.WriteToDisk {
		t.Errorf("expected WriteToDisk true")
	}
}

func TestToggleKeyboardShortcutsInhibit(t *testing.T) {
	a := ToggleKeyboardShortcutsInhibit{AName{"ToggleKeyboardShortcutsInhibit"}}
	if a.GetName() != "ToggleKeyboardShortcutsInhibit" {
		t.Errorf("expected name ToggleKeyboardShortcutsInhibit, got %s", a.GetName())
	}
}
