package action

import (
	"encoding/json"
	"fmt"
	"reflect"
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

func TestSetUintField(t *testing.T) {
	type target struct {
		U8  uint8
		U64 uint64
		I64 int64
		Str string
	}
	tg := target{U64: 7}
	v := reflect.ValueOf(&tg).Elem()

	setUintField(v, "U8", uint8(3))
	setUintField(v, "U64", uint64(9)) // already set, must not be overridden
	setUintField(v, "I64", int64(-2))
	setUintField(v, "Str", uint64(1)) // wrong kind, ignored
	setUintField(v, "Missing", uint64(1))

	assert.Equal(t, target{U8: 3, U64: 7, I64: -2}, tg)
}

func TestSetStringField(t *testing.T) {
	type target struct {
		Name  string
		Other string
		N     uint64
	}
	tg := target{Other: "keep"}
	v := reflect.ValueOf(&tg).Elem()

	setStringField(v, "Name", "set")
	setStringField(v, "Other", "override")
	setStringField(v, "N", "wrong kind")

	assert.Equal(t, target{Name: "set", Other: "keep"}, tg)
}
