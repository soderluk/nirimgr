package floating

import (
	"errors"
	"testing"

	"github.com/soderluk/nirimgr/internal/domain/action"
	"github.com/soderluk/nirimgr/internal/domain/model"
	"github.com/soderluk/nirimgr/internal/niri/niritest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testWindow is a 400x300 floating window at (500, 200) in the workspace view.
func testWindow() *model.Window {
	return &model.Window{
		ID:         42,
		IsFocused:  true,
		IsFloating: true,
		Layout: model.WindowLayout{
			WindowSize:             []int32{400, 300},
			TilePosInWorkspaceView: []float64{500, 200},
		},
	}
}

// testOutput is a 1920x1080 output.
func testOutput() *model.Output {
	return &model.Output{Name: "DP-1", Logical: model.LogicalOutput{Width: 1920, Height: 1080}}
}

func newFake() *niritest.Fake {
	return &niritest.Fake{
		Windows: []*model.Window{
			{ID: 1, IsFloating: true},
			testWindow(),
		},
		Workspaces: []*model.Workspace{
			{ID: 1, Output: "HDMI-A-1"},
			{ID: 2, Output: "DP-1", IsFocused: true},
		},
		Outputs: []*model.Output{
			{Name: "HDMI-A-1", Logical: model.LogicalOutput{Width: 800, Height: 600}},
			testOutput(),
		},
	}
}

func TestEdgePosition(t *testing.T) {
	tests := []struct {
		direction  string
		border     float64
		wantX      float64
		wantY      float64
		wantErrMsg string
	}{
		// left: border + correction + struts, y - correction
		{direction: "left", border: 1, wantX: 60, wantY: 166},
		// right: (1920 - 400 - border) - (correction + struts)
		{direction: "right", border: 10, wantX: 1451, wantY: 166},
		// up: x, border + correction + struts
		{direction: "up", border: 1, wantX: 500, wantY: 60},
		// down: x, (1080 - 300 - border) - 2*(correction + struts)
		{direction: "down", border: 1, wantX: 500, wantY: 661},
		{direction: "sideways", wantErrMsg: "invalid direction provided"},
	}
	for _, tt := range tests {
		t.Run(tt.direction, func(t *testing.T) {
			x, y, err := edgePosition(tt.direction, tt.border, testWindow(), testOutput())
			if tt.wantErrMsg != "" {
				assert.EqualError(t, err, tt.wantErrMsg)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantX, x)
			assert.Equal(t, tt.wantY, y)
		})
	}
}

func TestMoveToEdge(t *testing.T) {
	client := newFake()

	require.NoError(t, New(client).MoveToEdge("right", 1))

	require.Len(t, client.Performed, 1)
	act, ok := client.Performed[0].(*action.MoveFloatingWindow)
	require.True(t, ok, "expected *action.MoveFloatingWindow, got %T", client.Performed[0])
	assert.Equal(t, "MoveFloatingWindow", act.GetName())
	assert.Equal(t, uint64(42), act.ID)
	assert.Equal(t, 1460.0, act.X.SetFixed)
	assert.Equal(t, 166.0, act.Y.SetFixed)
}

func TestMoveToEdge_Errors(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*niritest.Fake)
		wantErr string
	}{
		{
			name:    "list windows fails",
			modify:  func(f *niritest.Fake) { f.Err = errors.New("socket closed") },
			wantErr: "could not get windows",
		},
		{
			name:    "no focused floating window",
			modify:  func(f *niritest.Fake) { f.Windows = f.Windows[:1] },
			wantErr: "no active floating window",
		},
		{
			name:    "no focused workspace",
			modify:  func(f *niritest.Fake) { f.Workspaces = f.Workspaces[:1] },
			wantErr: "could not get focused workspace",
		},
		{
			name:    "output of focused workspace missing",
			modify:  func(f *niritest.Fake) { f.Outputs = f.Outputs[:1] },
			wantErr: "could not get output",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newFake()
			tt.modify(client)

			assert.EqualError(t, New(client).MoveToEdge("left", 1), tt.wantErr)
			assert.Empty(t, client.Performed)
		})
	}
}

func TestMoveToEdge_InvalidDirection(t *testing.T) {
	client := newFake()

	assert.EqualError(t, New(client).MoveToEdge("sideways", 1), "invalid direction provided")
	assert.Empty(t, client.Performed)
}
