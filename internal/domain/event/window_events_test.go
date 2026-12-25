package event

import (
	"testing"

	"github.com/soderluk/nirimgr/internal/domain/model"
)

func TestWindowsChanged(t *testing.T) {
	w := &model.Window{ID: 5}
	e := WindowsChanged{
		EName:   EName{Name: "WindowsChanged"},
		Windows: []*model.Window{w},
	}
	if len(e.Windows) != 1 || e.Windows[0].ID != 5 {
		t.Errorf("unexpected windows data")
	}
}

func TestWindowOpenedOrChanged(t *testing.T) {
	w := &model.Window{ID: 8}
	e := WindowOpenedOrChanged{
		EName:  EName{Name: "WindowOpenedOrChanged"},
		Window: w,
	}
	if e.Window == nil || e.Window.ID != 8 {
		t.Errorf("unexpected window data")
	}
}

func TestWindowClosed(t *testing.T) {
	e := WindowClosed{
		EName: EName{Name: "WindowClosed"},
		ID:    11,
	}
	if e.ID != 11 {
		t.Errorf("unexpected closed window ID")
	}
}

func TestWindowFocusChanged(t *testing.T) {
	e := WindowFocusChanged{
		EName: EName{Name: "WindowFocusChanged"},
		ID:    13,
	}
	if e.ID != 13 {
		t.Errorf("unexpected focused window ID")
	}
}

func TestWindowUrgencyChanged(t *testing.T) {
	e := WindowUrgencyChanged{
		EName:  EName{Name: "WindowUrgencyChanged"},
		ID:     15,
		Urgent: true,
	}
	if !e.Urgent || e.ID != 15 {
		t.Errorf("unexpected urgency or ID")
	}
}
