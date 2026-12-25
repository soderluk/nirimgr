package cli

import (
	"bytes"
	"errors"
	"testing"

	"github.com/soderluk/nirimgr/internal/domain/action"
	"github.com/soderluk/nirimgr/internal/domain/model"
	"github.com/soderluk/nirimgr/internal/niri/niritest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// run executes the root command with args against client and returns its output.
func run(t *testing.T, client *niritest.Fake, args ...string) (string, error) {
	t.Helper()
	root := NewRootCmd(&model.Config{}, client)
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(args)
	err := root.Execute()
	return out.String(), err
}

func TestNewRootCmd_Commands(t *testing.T) {
	root := NewRootCmd(&model.Config{}, &niritest.Fake{})

	for _, path := range [][]string{
		{"events"},
		{"list"},
		{"scratch", "move"},
		{"scratch", "show"},
		{"scratch", "spawn-or-focus"},
		{"floating", "move"},
	} {
		cmd, rest, err := root.Find(path)
		require.NoError(t, err, path)
		assert.Empty(t, rest, path)
		assert.Equal(t, path[len(path)-1], cmd.Name(), path)
	}
}

func TestEvents(t *testing.T) {
	// The fake stream is closed right away, so the command returns.
	_, err := run(t, &niritest.Fake{}, "events")
	require.NoError(t, err)
}

func TestEvents_StreamErrorIsReturnedWithoutUsage(t *testing.T) {
	streamErr := errors.New("no socket")

	out, err := run(t, &niritest.Fake{Err: streamErr}, "events")

	require.ErrorIs(t, err, streamErr)
	require.NotContains(t, out, "Usage:")
}

func TestScratchMove(t *testing.T) {
	client := &niritest.Fake{
		Workspaces: []*model.Workspace{{ID: 3, Name: "scratchpad"}},
		Replies:    map[model.NiriRequest][]byte{model.FocusedWindow: []byte(`{"id":10}`)},
	}

	_, err := run(t, client, "scratch", "move")
	require.NoError(t, err)

	require.NotEmpty(t, client.Performed)
	assert.Equal(t, "MoveWindowToWorkspace", client.Performed[0].GetName())
}

func TestScratchShow_EmptyScratchpad(t *testing.T) {
	client := &niritest.Fake{Workspaces: []*model.Workspace{
		{ID: 1, Name: "main", IsFocused: true},
		{ID: 3, Name: "scratchpad"},
	}}

	_, err := run(t, client, "scratch", "show")
	require.NoError(t, err)
	assert.Empty(t, client.Performed)
}

func TestScratchSpawnOrFocus_RequiresAppID(t *testing.T) {
	_, err := run(t, &niritest.Fake{}, "scratch", "spawn-or-focus")
	require.ErrorContains(t, err, "accepts 1 arg(s)")
}

func TestScratchMove_ErrorIsReturnedWithoutUsage(t *testing.T) {
	out, err := run(t, &niritest.Fake{}, "scratch", "move")
	require.ErrorContains(t, err, "scratchpad")
	assert.NotContains(t, out, "Usage:")
}

func TestFloatingMove(t *testing.T) {
	client := &niritest.Fake{
		Windows: []*model.Window{{
			ID: 42, IsFocused: true, IsFloating: true,
			Layout: model.WindowLayout{WindowSize: []int32{400, 300}, TilePosInWorkspaceView: []float64{500, 200}},
		}},
		Workspaces: []*model.Workspace{{ID: 1, Output: "DP-1", IsFocused: true}},
		Outputs:    []*model.Output{{Name: "DP-1", Logical: model.LogicalOutput{Width: 1920, Height: 1080}}},
	}

	_, err := run(t, client, "floating", "move", "left")
	require.NoError(t, err)

	require.Len(t, client.Performed, 1)
	_, ok := client.Performed[0].(*action.MoveFloatingWindow)
	assert.True(t, ok, "expected *action.MoveFloatingWindow, got %T", client.Performed[0])
}

func TestFloatingMove_NoFloatingWindow(t *testing.T) {
	out, err := run(t, &niritest.Fake{}, "floating", "move", "left")
	require.ErrorContains(t, err, "no active floating window")
	assert.NotContains(t, out, "Usage:")
}

func TestList(t *testing.T) {
	tests := []struct {
		arg  string
		want []string
	}{
		{"actions", []string{"nirimgr supports the following actions:", "FocusWindow", "MoveFloatingWindow"}},
		{"events", []string{"nirimgr supports the following events:", "WindowOpenedOrChanged", "WorkspacesChanged"}},
	}
	for _, tt := range tests {
		t.Run(tt.arg, func(t *testing.T) {
			out, err := run(t, &niritest.Fake{}, "list", tt.arg)
			require.NoError(t, err)
			for _, want := range tt.want {
				assert.Contains(t, out, want)
			}
		})
	}
}

func TestList_Unknown(t *testing.T) {
	_, err := run(t, &niritest.Fake{}, "list", "bogus")
	require.ErrorContains(t, err, `unknown list type "bogus"`)
}

func TestExtractFields(t *testing.T) {
	fields := extractFields(&action.FocusWindow{ID: 7})
	assert.Equal(t, map[string]any{"ID": uint64(7)}, fields)
}
