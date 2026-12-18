package action

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/soderluk/nirimgr/internal/domain/model"
	"github.com/stretchr/testify/assert"
)

type DummyAction struct {
	AName
	ID        uint64                `json:"id"`
	Reference WorkspaceReferenceArg `json:"reference"`
}

type ExpectedDynamicID struct {
	ID, WindowID, ActiveWindowID, WorkspaceID, ReferenceID uint64
	ReferenceIndex, Index                                  uint8
	ReferenceName                                          string
}

func TestHandleDynamicIDs(t *testing.T) {
	registry["dummy_action"] = func() Action { return &DummyAction{AName: AName{Name: "dummy_action"}} }
	defer delete(registry, "dummy_action")

	// Prepare JSON for DummyAction
	payload := map[string]any{}
	d, err := json.Marshal(payload)
	assert.NoError(t, err)

	possibleKeyList := []struct {
		keys     model.PossibleKeys
		expected ExpectedDynamicID
	}{
		{
			keys:     model.PossibleKeys{ID: 123, WindowID: 456, ActiveWindowID: 789, WorkspaceID: 321, Index: 1, Reference: model.ReferenceKeys{ID: 123}},
			expected: ExpectedDynamicID{ID: 123, WindowID: 123, ActiveWindowID: 789, WorkspaceID: 321, Index: 1, ReferenceID: 123},
		},
		{
			keys:     model.PossibleKeys{WindowID: 456},
			expected: ExpectedDynamicID{WindowID: 456},
		},
		{
			keys:     model.PossibleKeys{ActiveWindowID: 789},
			expected: ExpectedDynamicID{ActiveWindowID: 789},
		},
		{
			keys:     model.PossibleKeys{WorkspaceID: 321},
			expected: ExpectedDynamicID{WorkspaceID: 321},
		},
		{
			keys:     model.PossibleKeys{Reference: model.ReferenceKeys{ID: 111}},
			expected: ExpectedDynamicID{ReferenceID: 111},
		},
		{
			keys:     model.PossibleKeys{Reference: model.ReferenceKeys{Index: 2}},
			expected: ExpectedDynamicID{ReferenceIndex: 2},
		},
		{
			keys:     model.PossibleKeys{Reference: model.ReferenceKeys{Name: "RefName"}},
			expected: ExpectedDynamicID{ReferenceName: "RefName"},
		},
	}
	for i, test := range possibleKeyList {
		a := FromRegistry("dummy_action", d)
		a = HandleDynamicIDs(a, test.keys)
		dummy, ok := a.(*DummyAction)
		assert.True(t, ok)
		assert.Equal(t, test.expected.ID, dummy.ID, fmt.Sprintf("%d: ID", i))
		assert.Equal(t, test.expected.ReferenceID, dummy.Reference.ID, fmt.Sprintf("%d: Reference.ID", i))
		assert.Equal(t, test.expected.ReferenceIndex, dummy.Reference.Index, fmt.Sprintf("%d: Reference.Index", i))
		assert.Equal(t, test.expected.ReferenceName, dummy.Reference.Name, fmt.Sprintf("%d: Reference.Name", i))
	}
}
