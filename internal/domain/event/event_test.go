package event

import (
	"testing"

	"github.com/soderluk/nirimgr/internal/domain/model"
	"github.com/stretchr/testify/assert"
)

func TestEName_GetName(t *testing.T) {
	name := "TestEvent"
	e := EName{Name: name}
	if e.GetName() != name {
		t.Errorf("expected %s, got %s", name, e.GetName())
	}
}

func TestRepr(t *testing.T) {
	assert.Equal(t, "", Repr(nil))
	assert.Equal(t, "WindowClosed", Repr(&WindowClosed{}))
	assert.Equal(t, "WindowClosed", Repr(WindowClosed{}))
	assert.Equal(t, "Window", Repr(&model.Window{ID: 1}))
	assert.Equal(t, "[]int", Repr([]int{}))
}
