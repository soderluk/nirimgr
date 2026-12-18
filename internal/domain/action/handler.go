package action

import (
	"reflect"

	"github.com/soderluk/nirimgr/internal/common"
	"github.com/soderluk/nirimgr/internal/domain/model"
)

// HandleDynamicIDs assigns the given possible keys to the action.
//
// These are IDs or references we need to dynamically assign to the action,
// if they exist. For the reference, the ID takes precedence, then Index, and at
// last the Name.
// This is used for the matching of workspaces and windows. Since we only get to know
// the necessary IDs during runtime, we want to be able to set them dynamically.
func HandleDynamicIDs(a Action, possibleKeys model.PossibleKeys) Action {
	value := reflect.ValueOf(a)
	// nolint:govet
	if value.Kind() == reflect.Pointer {
		value = value.Elem()
	}

	// Set direct fields if present
	if possibleKeys.ID != 0 {
		common.SetUintField(value, "ID", possibleKeys.ID)
	}
	if possibleKeys.WindowID != 0 {
		common.SetUintField(value, "WindowID", possibleKeys.WindowID)
	}
	if possibleKeys.ActiveWindowID != 0 {
		common.SetUintField(value, "ActiveWindowID", possibleKeys.ActiveWindowID)
	}
	if possibleKeys.WorkspaceID != 0 {
		common.SetUintField(value, "WorkspaceID", possibleKeys.WorkspaceID)
	}
	if possibleKeys.Index != 0 {
		common.SetUintField(value, "Index", possibleKeys.Index)
	}

	// Handle Reference struct if present
	referenceField := value.FieldByName("Reference")
	if referenceField.IsValid() && referenceField.CanSet() && referenceField.Kind() == reflect.Struct {
		if possibleKeys.Reference.ID != 0 {
			common.SetUintField(referenceField, "ID", possibleKeys.Reference.ID)
		} else if possibleKeys.Reference.Index != 0 {
			common.SetUintField(referenceField, "Index", possibleKeys.Reference.Index)
		} else if possibleKeys.Reference.Name != "" {
			common.SetStringField(referenceField, "Name", possibleKeys.Reference.Name)
		}
	}
	return a
}
