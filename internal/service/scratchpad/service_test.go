package scratchpad

import (
	"encoding/json"
	"errors"
	"os/exec"
	"testing"

	"github.com/soderluk/nirimgr/internal/domain/action"
	"github.com/soderluk/nirimgr/internal/domain/model"
	"github.com/soderluk/nirimgr/internal/niri/niritest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newFake returns a fake with a scratchpad workspace (ID 3) and a focused workspace (ID 1).
func newFake() *niritest.Fake {
	return &niritest.Fake{
		Workspaces: []*model.Workspace{
			{ID: 1, Name: "main", IsFocused: true, IsActive: true},
			{ID: 3, Name: "scratchpad"},
		},
		Replies: map[model.NiriRequest][]byte{
			model.FocusedWindow: []byte(`{"id":10,"title":"focused"}`),
		},
	}
}

// mockLauncher makes runCommand print the given selection, as if the user picked it in the launcher.
func mockLauncher(t *testing.T, selection string) {
	t.Helper()
	original := execCommand
	t.Cleanup(func() { execCommand = original })
	execCommand = func(string, ...string) *exec.Cmd {
		return exec.Command("printf", "%s\n", selection)
	}
}

func TestMove(t *testing.T) {
	client := newFake()

	require.NoError(t, New(client, &model.Config{}).Move())

	assert.Equal(t, []action.Action{
		action.MoveWindowToWorkspace{
			AName:     action.AName{Name: "MoveWindowToWorkspace"},
			WindowID:  10,
			Reference: action.WorkspaceReferenceArg{ID: 3},
			Focus:     false,
		},
		action.MoveWindowToFloating{
			AName: action.AName{Name: "MoveWindowToFloating"},
			ID:    10,
		},
	}, client.Performed)
}

func TestMove_ConfiguredWorkspace(t *testing.T) {
	client := newFake()
	client.Workspaces = append(client.Workspaces, &model.Workspace{ID: 7, Name: "parking"})

	require.NoError(t, New(client, &model.Config{ScratchpadWorkspace: "parking"}).Move())

	require.Len(t, client.Performed, 2)
	assert.Equal(t, uint64(7), client.Performed[0].(action.MoveWindowToWorkspace).Reference.ID)
}

func TestMove_NoScratchpadWorkspace(t *testing.T) {
	client := newFake()
	client.Workspaces = client.Workspaces[:1]

	err := New(client, &model.Config{}).Move()

	assert.ErrorContains(t, err, "scratchpad workspace")
	assert.Empty(t, client.Performed)
}

func TestMove_NoFocusedWindow(t *testing.T) {
	client := newFake()
	client.Replies[model.FocusedWindow] = []byte(`null`)

	err := New(client, &model.Config{}).Move()

	assert.EqualError(t, err, "no focused window")
	assert.Empty(t, client.Performed)
}

func TestMove_ActionErrorIsLoggedNotReturned(t *testing.T) {
	client := newFake()
	client.ActionErr = errors.New("boom")

	assert.NoError(t, New(client, &model.Config{}).Move())
	assert.Len(t, client.Performed, 2)
}

func TestShow_SingleWindow(t *testing.T) {
	client := newFake()
	client.Windows = []*model.Window{
		{ID: 10, WorkspaceID: 1},
		{ID: 20, WorkspaceID: 3},
	}
	cfg := &model.Config{
		ShowScratchpadActions: map[string]json.RawMessage{"CenterWindow": json.RawMessage(`{}`)},
	}

	require.NoError(t, New(client, cfg).Show())

	require.Len(t, client.Performed, 3)
	assert.Equal(t, action.MoveWindowToWorkspace{
		AName:     action.AName{Name: "MoveWindowToWorkspace"},
		WindowID:  20,
		Reference: action.WorkspaceReferenceArg{ID: 1},
		Focus:     true,
	}, client.Performed[0])
	assert.Equal(t, action.FocusWindow{AName: action.AName{Name: "FocusWindow"}, ID: 20}, client.Performed[1])
	center, ok := client.Performed[2].(*action.CenterWindow)
	require.True(t, ok, "configured action should be performed, got %T", client.Performed[2])
	assert.Equal(t, uint64(20), center.ID, "configured action should get the window ID")
}

func TestShow_EmptyScratchpad(t *testing.T) {
	client := newFake()
	client.Windows = []*model.Window{{ID: 10, WorkspaceID: 1}}

	assert.NoError(t, New(client, &model.Config{}).Show())
	assert.Empty(t, client.Performed)
}

func TestShow_MultipleWindowsUsesLauncher(t *testing.T) {
	mockLauncher(t, "1")
	client := newFake()
	client.Windows = []*model.Window{
		{ID: 20, WorkspaceID: 3, Title: "first"},
		{ID: 21, WorkspaceID: 3, Title: "second"},
		{ID: 22, WorkspaceID: 3, Title: "third"},
	}

	require.NoError(t, New(client, &model.Config{}).Show())

	require.Len(t, client.Performed, 2)
	assert.Equal(t, uint64(21), client.Performed[0].(action.MoveWindowToWorkspace).WindowID)
}

func TestShow_LauncherSelectionOutOfRange(t *testing.T) {
	mockLauncher(t, "5")
	client := newFake()
	client.Windows = []*model.Window{
		{ID: 20, WorkspaceID: 3},
		{ID: 21, WorkspaceID: 3},
	}

	err := New(client, &model.Config{}).Show()

	assert.ErrorContains(t, err, "out of range")
	assert.Empty(t, client.Performed)
}

func TestShow_LauncherCancelled(t *testing.T) {
	mockLauncher(t, "")
	client := newFake()
	client.Windows = []*model.Window{
		{ID: 20, WorkspaceID: 3},
		{ID: 21, WorkspaceID: 3},
	}

	err := New(client, &model.Config{}).Show()

	assert.ErrorContains(t, err, "could not parse launcher selection")
	assert.Empty(t, client.Performed)
}

func TestShow_ListWindowsError(t *testing.T) {
	client := newFake()
	client.Err = errors.New("socket closed")

	assert.Error(t, New(client, &model.Config{}).Show())
}

func spawnConfig() *model.Config {
	return &model.Config{
		SpawnOrFocus: model.SpawnOrFocus{
			Rules:    []model.Rule{{Match: []model.Match{{AppID: "kitty"}}}},
			Commands: map[string][]string{"kitty": {"kitty", "--class", "kitty-scratch"}},
		},
	}
}

func TestSpawnOrFocus(t *testing.T) {
	tests := []struct {
		name    string
		windows []*model.Window
		want    action.Action
	}{
		{
			name:    "no matching window spawns the command",
			windows: []*model.Window{{ID: 1, AppID: "firefox"}},
			want:    action.Spawn{AName: action.AName{Name: "Spawn"}, Command: []string{"kitty", "--class", "kitty-scratch"}},
		},
		{
			name:    "unfocused matching window is focused",
			windows: []*model.Window{{ID: 1, AppID: "firefox", IsFocused: true}, {ID: 2, AppID: "kitty"}},
			want:    action.FocusWindow{AName: action.AName{Name: "FocusWindow"}, ID: 2},
		},
		{
			name:    "focused matching window focuses the previous window",
			windows: []*model.Window{{ID: 2, AppID: "kitty", IsFocused: true}},
			want:    action.FocusWindowPrevious{AName: action.AName{Name: "FocusWindowPrevious"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &niritest.Fake{Windows: tt.windows}

			require.NoError(t, New(client, spawnConfig()).SpawnOrFocus("kitty"))

			assert.Equal(t, []action.Action{tt.want}, client.Performed)
		})
	}
}

func TestSpawnOrFocus_UnknownApp(t *testing.T) {
	client := &niritest.Fake{}

	err := New(client, spawnConfig()).SpawnOrFocus("alacritty")

	assert.ErrorContains(t, err, "could not read command for alacritty")
	assert.Empty(t, client.Performed)
}

func TestSpawnOrFocus_ActionError(t *testing.T) {
	client := &niritest.Fake{ActionErr: errors.New("denied")}

	err := New(client, spawnConfig()).SpawnOrFocus("kitty")

	assert.ErrorContains(t, err, "denied")
}

func TestGetWorkspace(t *testing.T) {
	svc := New(newFake(), &model.Config{})

	for wtype, wantID := range map[string]uint64{"": 3, "scratchpad": 3, "focused": 1, "active": 1} {
		ws, err := svc.getWorkspace(wtype)
		require.NoError(t, err, wtype)
		assert.Equal(t, wantID, ws.ID, wtype)
	}

	_, err := svc.getWorkspace("bogus")
	assert.ErrorContains(t, err, "invalid type")
}
