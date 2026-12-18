package event

import (
	"testing"

	"github.com/soderluk/nirimgr/internal/domain/model"
)

func TestKeyboardLayoutsChanged(t *testing.T) {
	kl := model.KeyboardLayouts{Names: []string{"us", "se"}}
	e := KeyboardLayoutsChanged{
		EName:           EName{Name: "KeyboardLayoutsChanged"},
		KeyboardLayouts: kl,
	}
	if len(e.KeyboardLayouts.Names) != 2 {
		t.Errorf("unexpected keyboard layouts")
	}
}

func TestKeyboardLayoutSwitched(t *testing.T) {
	e := KeyboardLayoutSwitched{
		EName: EName{Name: "KeyboardLayoutSwitched"},
		Idx:   2,
	}
	if e.Idx != 2 {
		t.Errorf("unexpected layout index")
	}
}

func TestOverviewOpenedOrClosed(t *testing.T) {
	e := OverviewOpenedOrClosed{
		EName:  EName{Name: "OverviewOpenedOrClosed"},
		IsOpen: true,
	}
	if !e.IsOpen {
		t.Errorf("overview should be open")
	}
}
