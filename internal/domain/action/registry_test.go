package action

import (
	"encoding/json"
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestActionRegistryCreatesCorrectTypes(t *testing.T) {
	for name, model := range registry {
		action := model()
		if action == nil {
			t.Errorf("registry[%q] returned nil", name)
		}
		if action.GetName() != name {
			t.Errorf("registry[%q] returned action with name %q", name, action.GetName())
		}
	}
}

func TestFromRegistryMissingAction(t *testing.T) {
	// Should return nil if action type is not registered
	payload := map[string]any{"id": 1}
	d, err := json.Marshal(payload)
	assert.NoError(t, err)
	a := FromRegistry("nonexistent_action", d)
	assert.Nil(t, a)
}

type ExpectedRawActions struct {
	ID, ReferenceID uint64
}

func TestParseRawActions(t *testing.T) {
	// Register dummy action
	registry["dummy_action"] = func() Action { return &DummyAction{AName: AName{Name: "dummy_action"}} }
	registry["dummy_action_2"] = func() Action { return &DummyAction{AName: AName{Name: "dummy_action_2"}} }
	defer delete(registry, "dummy_action")
	defer delete(registry, "dummy_action_2")

	tests := []struct {
		keys     map[string]json.RawMessage
		expected ExpectedRawActions
	}{
		{
			keys: map[string]json.RawMessage{
				"dummy_action": []byte(`{"id": 42, "reference": {"id": 50}}`),
			},
			expected: ExpectedRawActions{ID: 42, ReferenceID: 50},
		},
		{
			keys: map[string]json.RawMessage{
				"dummy_action_2": []byte(`{"id": 99, "reference": {"id": 55}}`),
			},
			expected: ExpectedRawActions{ID: 99, ReferenceID: 55},
		},
	}
	for i, test := range tests {
		actions := ParseRawActions(test.keys)
		assert.Len(t, actions, 1)
		dummy, ok := actions[0].(*DummyAction)
		assert.True(t, ok, "%d: not a DummyAction", i)
		assert.Equal(t, test.expected.ID, dummy.ID, "%d: ID", i)
		assert.Equal(t, test.expected.ReferenceID, dummy.Reference.ID, "%d: Reference.ID", i)
	}

	// Test with multiple actions in the map, order-independent
	raw := map[string]json.RawMessage{
		"dummy_action":   []byte(`{"id": 42, "reference": {"id": 50}}`),
		"foo":            []byte(`{"id": 1}`),
		"dummy_action_2": []byte(`{"id": 99, "reference": {"id": 55}}`),
	}
	actions := ParseRawActions(raw)
	assert.Len(t, actions, 2)
	found := map[uint64]*DummyAction{}
	for _, act := range actions {
		if d, ok := act.(*DummyAction); ok {
			found[d.ID] = d
		}
	}
	a1, ok1 := found[42]
	a2, ok2 := found[99]
	assert.True(t, ok1)
	assert.True(t, ok2)
	assert.Equal(t, uint64(50), a1.Reference.ID)
	assert.Equal(t, uint64(55), a2.Reference.ID)
}

func TestGet(t *testing.T) {
	factory, ok := Get("Quit")
	assert.True(t, ok)
	assert.Equal(t, "Quit", factory().GetName())

	_, ok = Get("nonexistent_action")
	assert.False(t, ok)
}

func TestList(t *testing.T) {
	names := List()
	assert.Len(t, names, len(registry))
	assert.True(t, sort.StringsAreSorted(names))
}
