// Package floating implements the floating window use cases.
package floating

import (
	"encoding/json"
	"errors"

	"github.com/soderluk/nirimgr/internal/domain/action"
	"github.com/soderluk/nirimgr/internal/domain/model"
	"github.com/soderluk/nirimgr/internal/niri"
)

const (
	// struts is the space reserved at the screen edges.
	struts = 25.0
	// correction compensates for the offset between the tile and window position.
	correction = 34.0
)

// Service implements the floating window use cases.
type Service struct {
	client niri.Client
}

// New returns a new Service using the given niri client.
func New(client niri.Client) *Service {
	return &Service{client: client}
}

// MoveToEdge moves the focused floating window to the given edge of its output.
//
// direction is one of left, right, up or down. border is the gap to leave between
// the window and the edge; it must be at least 1, otherwise the x position is dropped.
// This is from https://github.com/YaLTeR/niri/discussions/1656#discussioncomment-14268880
func (s *Service) MoveToEdge(direction string, border float64) error {
	windows, err := s.client.ListWindows()
	if err != nil {
		return errors.New("could not get windows")
	}
	window, err := model.FilterWindowsChain(windows, func(w *model.Window) bool {
		return w.IsFocused && w.IsFloating
	}).First()
	if err != nil {
		return errors.New("no active floating window")
	}

	workspaces, err := s.client.ListWorkspaces()
	if err != nil {
		return errors.New("could not get workspaces")
	}
	workspace, err := model.FilterWorkspacesChain(workspaces, func(w *model.Workspace) bool {
		return w.IsFocused
	}).First()
	if err != nil {
		return errors.New("could not get focused workspace")
	}

	outputs, err := s.client.ListOutputs()
	if err != nil {
		return errors.New("could not get outputs")
	}
	output, err := model.FilterOutputsChain(outputs, func(o *model.Output) bool {
		return o.Name == workspace.Output
	}).First()
	if err != nil {
		return errors.New("could not get output")
	}

	newX, newY, err := edgePosition(direction, border, window, output)
	if err != nil {
		return err
	}

	data := map[string]any{
		"x": map[string]float64{
			"SetFixed": newX,
		},
		"y": map[string]float64{
			"SetFixed": newY,
		},
	}
	jsonData, err := json.Marshal(data)
	if err != nil {
		return errors.New("error parsing action json data")
	}
	act := action.FromRegistry("MoveFloatingWindow", jsonData)
	act = action.HandleDynamicIDs(act, model.PossibleKeys{ID: window.ID})
	return s.client.PerformAction(act)
}

// edgePosition returns the new window position when moving the window to the given edge of the output.
func edgePosition(direction string, border float64, window *model.Window, output *model.Output) (float64, float64, error) {
	width := float64(window.Layout.WindowSize[0])
	height := float64(window.Layout.WindowSize[1])
	x := float64(window.Layout.TilePosInWorkspaceView[0])
	y := float64(window.Layout.TilePosInWorkspaceView[1])

	screenWidth := float64(output.Logical.Width)
	screenHeight := float64(output.Logical.Height)

	switch direction {
	case "left":
		return border + correction + struts, y - correction, nil
	case "right":
		return (screenWidth - width - border) - (correction + struts), y - correction, nil
	case "up":
		return x, border + correction + struts, nil
	case "down":
		return x, (screenHeight - height - border) - 2*(correction+struts), nil
	default:
		return 0, 0, errors.New("invalid direction provided")
	}
}
