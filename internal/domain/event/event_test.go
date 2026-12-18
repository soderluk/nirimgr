package event

import "testing"

func TestEName_GetName(t *testing.T) {
	name := "TestEvent"
	e := EName{Name: name}
	if e.GetName() != name {
		t.Errorf("expected %s, got %s", name, e.GetName())
	}
}
