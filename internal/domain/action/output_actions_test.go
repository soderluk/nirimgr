package action

import (
	"testing"
)

func TestPowerOnMonitors(t *testing.T) {
	a := PowerOnMonitors{AName{"PowerOnMonitors"}}
	if a.GetName() != "PowerOnMonitors" {
		t.Errorf("expected name PowerOnMonitors, got %s", a.GetName())
	}
}
