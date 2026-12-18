package event

import (
	"testing"

	"github.com/soderluk/nirimgr/internal/domain/model"
)

func TestWorkspacesChanged(t *testing.T) {
	ws := &model.Workspace{ID: 1}
	e := WorkspacesChanged{
		EName:      EName{Name: "WorkspacesChanged"},
		Workspaces: []*model.Workspace{ws},
	}
	if len(e.Workspaces) != 1 || e.Workspaces[0].ID != 1 {
		t.Errorf("unexpected workspace data")
	}
}

func TestWorkspaceUrgencyChanged(t *testing.T) {
	e := WorkspaceUrgencyChanged{
		EName:  EName{Name: "WorkspaceUrgencyChanged"},
		ID:     42,
		Urgent: true,
	}
	if !e.Urgent || e.ID != 42 {
		t.Errorf("unexpected urgency or ID")
	}
}

func TestWorkspaceActivated(t *testing.T) {
	e := WorkspaceActivated{
		EName:   EName{Name: "WorkspaceActivated"},
		ID:      7,
		Focused: true,
	}
	if !e.Focused || e.ID != 7 {
		t.Errorf("unexpected focus or ID")
	}
}

func TestWorkspaceActiveWindowChanged(t *testing.T) {
	e := WorkspaceActiveWindowChanged{
		EName:          EName{Name: "WorkspaceActiveWindowChanged"},
		WorkspaceID:    3,
		ActiveWindowID: 99,
	}
	if e.WorkspaceID != 3 || e.ActiveWindowID != 99 {
		t.Errorf("unexpected workspace or window ID")
	}
}
