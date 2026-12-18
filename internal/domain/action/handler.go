package action

import (
	"log/slog"
	"reflect"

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
		setUintField(value, "ID", possibleKeys.ID)
	}
	if possibleKeys.WindowID != 0 {
		setUintField(value, "WindowID", possibleKeys.WindowID)
	}
	if possibleKeys.ActiveWindowID != 0 {
		setUintField(value, "ActiveWindowID", possibleKeys.ActiveWindowID)
	}
	if possibleKeys.WorkspaceID != 0 {
		setUintField(value, "WorkspaceID", possibleKeys.WorkspaceID)
	}
	if possibleKeys.Index != 0 {
		setUintField(value, "Index", possibleKeys.Index)
	}

	// Handle Reference struct if present
	referenceField := value.FieldByName("Reference")
	if referenceField.IsValid() && referenceField.CanSet() && referenceField.Kind() == reflect.Struct {
		if possibleKeys.Reference.ID != 0 {
			setUintField(referenceField, "ID", possibleKeys.Reference.ID)
		} else if possibleKeys.Reference.Index != 0 {
			setUintField(referenceField, "Index", possibleKeys.Reference.Index)
		} else if possibleKeys.Reference.Name != "" {
			setStringField(referenceField, "Name", possibleKeys.Reference.Name)
		}
	}
	return a
}

// setUintField is a helper function to set a uint64 field dynamically if present.
//
// Note that if the field already has a value, we don't want to override it.
func setUintField(field reflect.Value, fieldName string, val any) {
	f := field.FieldByName(fieldName)
	slog.Debug("setUintField", "field", field, "fieldName", fieldName, "value", val)
	if f.IsValid() && f.CanSet() {
		switch f.Kind() {
		case reflect.Uint8:
			if f.Uint() == 0 {
				f.SetUint(uint64(val.(uint8)))
			}
		case reflect.Uint64:
			if f.Uint() == 0 {
				f.SetUint(uint64(val.(uint64)))
			}
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			if f.Int() == 0 {
				f.SetInt(int64(val.(int64)))
			}
		}
	}
}

// setStringField is a helper function to set a string field dynamically if present.
func setStringField(field reflect.Value, fieldName string, val string) {
	f := field.FieldByName(fieldName)
	slog.Debug("setStringField", "field", field, "fieldName", fieldName, "value", val)
	if f.IsValid() && f.CanSet() && f.Kind() == reflect.String {
		if f.String() == "" {
			f.SetString(val)
		}
	}
}
