// Package action contains all the actions Niri currently supports.
//
// A thing to note: we need to add the AName embedded struct to all the actions:
//
//	AName{Name: "ActionName"}
//	Example:
//	type Quit struct{
//		AName
//		SkipConfirmation bool `json:"skip_confirmation"`
//	}
//
// because we don't want to add the receiver functions for all 130+ actions.
// Supporting just one GetName() function for the interface, gives us some leeway when
// working with the actions.
//
// See: https://yalter.github.io/niri/niri_ipc/enum.Action.html# for more details.
package action

// Action is the "base" interface for all the actions.
//
// NOTE: We have to use GetName, since the field is called Name.
type Action interface {
	GetName() string
}

// AName defines the name of the action.
type AName struct {
	Name string
}

// GetName returns the action name.
func (a AName) GetName() string {
	return a.Name
}
