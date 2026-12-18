package eventhandler

import (
	"encoding/json"
	"testing"

	"github.com/nalgeon/be"
	"github.com/soderluk/nirimgr/internal/domain/action"
	"github.com/soderluk/nirimgr/internal/domain/event"
	"github.com/soderluk/nirimgr/internal/domain/model"
)

// fakeClient records performed actions and replays the given events.
type fakeClient struct {
	events    []event.Event
	performed []action.Action
}

func (f *fakeClient) PerformAction(a action.Action) error {
	f.performed = append(f.performed, a)
	return nil
}

func (f *fakeClient) Send(model.NiriRequest) ([]byte, error)      { return nil, nil }
func (f *fakeClient) ListWindows() ([]*model.Window, error)       { return nil, nil }
func (f *fakeClient) ListWorkspaces() ([]*model.Workspace, error) { return nil, nil }
func (f *fakeClient) ListOutputs() ([]*model.Output, error)       { return nil, nil }

func (f *fakeClient) EventStream() (<-chan event.Event, error) {
	ch := make(chan event.Event, len(f.events))
	for _, e := range f.events {
		ch <- e
	}
	close(ch)
	return ch, nil
}

func TestUpdateWindowMatched_MatchAndAction(t *testing.T) {
	window := &model.Window{ID: 1, Title: "Test window", AppID: "test-app"}
	existingWindows := map[uint64]*model.Window{}

	cfg := &model.Config{
		Rules: []model.Rule{
			{
				Match: []model.Match{
					{
						AppID: "test-app",
					},
				},
			},
		},
	}
	svc := New(&fakeClient{}, cfg)
	svc.matchWindowAndPerformActions(window, existingWindows)
	if !window.Matched {
		t.Errorf("Expected window to be matched")
	}
}

func TestUpdateWorkspaceMatched_MatchAndAction(t *testing.T) {
	workspace := &model.Workspace{ID: 1, Name: "Test workspace", Output: "test-output"}
	existingWorkspaces := map[uint64]*model.Workspace{}

	cfg := &model.Config{
		Rules: []model.Rule{
			{
				Type: "workspace",
				Match: []model.Match{
					{
						Name: "Test workspace",
					},
				},
			},
		},
	}
	svc := New(&fakeClient{}, cfg)
	svc.matchWorkspaceAndPerformActions(workspace, existingWorkspaces)
	if !workspace.Matched {
		t.Errorf("Expected workspace to be matched")
	}
}

func TestRun_PerformsActionOnMatchedWindowOnce(t *testing.T) {
	cfg := &model.Config{
		Rules: []model.Rule{
			{
				Match: []model.Match{{AppID: "test-app"}},
				Actions: map[string]model.ActionConfig{
					"MoveWindowToFloating": {Params: json.RawMessage(`{}`)},
				},
			},
		},
	}
	win := &model.Window{ID: 7, AppID: "test-app"}
	client := &fakeClient{events: []event.Event{
		&event.WindowOpenedOrChanged{EName: event.EName{Name: "WindowOpenedOrChanged"}, Window: win},
		// Same window again: it was already matched, so no new action.
		&event.WindowOpenedOrChanged{EName: event.EName{Name: "WindowOpenedOrChanged"}, Window: &model.Window{ID: 7, AppID: "test-app"}},
	}}

	New(client, cfg).Run()

	be.Equal(t, len(client.performed), 1)
	be.Equal(t, client.performed[0].GetName(), "MoveWindowToFloating")
}

func TestEvaluateCondition(t *testing.T) {
	t.Run("pass", func(t *testing.T) {
		ev := event.WindowClosed{EName: event.EName{Name: "WindowClosed"}, ID: 1}
		got, _ := EvaluateCondition("model.ID == 1", ev)
		be.True(t, got)
		got, _ = EvaluateCondition("model.ID == 2", ev)
		be.True(t, !got)
	})
	t.Run("with error", func(t *testing.T) {
		ev := event.WindowFocusChanged{EName: event.EName{Name: "WindowFocusChanged"}, ID: 2}
		_, err := EvaluateCondition("model.Urgent == true", ev)
		be.Err(t, err)
	})
}
