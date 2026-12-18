package action

import (
	"testing"
)

func TestANameGetName(t *testing.T) {
	a := AName{Name: "TestAction"}
	if a.GetName() != "TestAction" {
		t.Errorf("AName.GetName() = %q, want %q", a.GetName(), "TestAction")
	}
}
