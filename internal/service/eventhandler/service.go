// Package eventhandler implements the event matching and dispatch loop.
//
// It listens to the niri event stream, matches windows/workspaces against the
// configured rules and performs the configured actions on them.
package eventhandler

import (
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/expr-lang/expr"
	"github.com/soderluk/nirimgr/internal/domain/action"
	"github.com/soderluk/nirimgr/internal/domain/event"
	"github.com/soderluk/nirimgr/internal/domain/model"
	"github.com/soderluk/nirimgr/internal/niri"
)

// Service handles the niri events according to the configuration.
type Service struct {
	client niri.Client
	cfg    *model.Config
}

// New returns a new Service using the given niri client and configuration.
func New(client niri.Client, cfg *model.Config) *Service {
	return &Service{client: client, cfg: cfg}
}

// Run starts listening on the event stream, and handle the events.
//
// Initially the thought was to support the "Dynamic open-float script, for Bitwarden and other windows that set title/app-id late":
// https://github.com/YaLTeR/niri/discussions/1599
// But it doesn't stop us from handling other types of events as well.
//
// Run returns an error if the event stream cannot be opened, and nil once the
// event stream is closed.
func (s *Service) Run() error {
	events, err := s.client.EventStream()
	if err != nil {
		return fmt.Errorf("could not get event stream: %w", err)
	}
	existingWindows := make(map[uint64]*model.Window)
	existingWorkspaces := make(map[uint64]*model.Workspace)

	// Any events we want to specifically listen to and perform actions on the event Window/Workspace/whatever.
	listenToEvents := s.cfg.Events

	for e := range events {
		// These events are specific for the matching logic of nirimgr.
		switch ev := e.(type) {
		case *event.WindowsChanged:
			slog.Debug("Handling event", "name", event.Repr(ev))
			for _, win := range ev.Windows {
				s.matchWindowAndPerformActions(win, existingWindows)
				existingWindows[win.ID] = win
			}
		case *event.WindowOpenedOrChanged:
			slog.Debug("Handling event", "name", event.Repr(ev))
			s.matchWindowAndPerformActions(ev.Window, existingWindows)
			existingWindows[ev.Window.ID] = ev.Window
		case *event.WindowClosed:
			slog.Debug("Handling event", "name", event.Repr(ev))
			delete(existingWindows, ev.ID)
		case *event.WorkspacesChanged:
			slog.Debug("Handling event", "name", event.Repr(ev))
			// Remove workspaces that are no longer present
			newWorkspaceIDs := make(map[uint64]struct{})
			for _, workspace := range ev.Workspaces {
				newWorkspaceIDs[workspace.ID] = struct{}{}
			}
			for id := range existingWorkspaces {
				if _, found := newWorkspaceIDs[id]; !found {
					slog.Debug("Removing workspace from existing workspaces", "id", id)
					delete(existingWorkspaces, id)
				}
			}
			for _, workspace := range ev.Workspaces {
				s.matchWorkspaceAndPerformActions(workspace, existingWorkspaces)
				existingWorkspaces[workspace.ID] = workspace
			}
		default:
			// Any events we're not specifically listening to, let's check if there are any configured events.
			if ev != nil {
				// Handle the event if it exists in the map
				if actionConfigs, exists := listenToEvents[ev.GetName()]; exists {
					for actionName, actionConfig := range actionConfigs {
						rawAction := map[string]json.RawMessage{
							actionName: actionConfig.Params,
						}
						// Perform each defined action on the event.
						for _, a := range action.ParseRawActions(rawAction) {
							evaluationResult, err := EvaluateCondition(actionConfig.When, ev)
							if err != nil {
								slog.Error("Error in EvaluateCondition", slog.Any("error", err))
							}
							if evaluationResult {
								possibleKeys := ev.GetPossibleKeys()
								a = action.HandleDynamicIDs(a, possibleKeys)
								if err := s.client.PerformAction(a); err != nil {
									slog.Error("Could not perform action", "action", a.GetName(), "error", err.Error())
								}
							} else {
								slog.Debug(
									"Not performing action",
									slog.String("name", actionName),
									slog.Bool("EvaluateCondition", evaluationResult),
								)
							}
						}
					}
				}
			}
		}
	}
	return nil
}

// matchWindowAndPerformActions updates the window struct if it matches the rule as configured in the config file.
//
// If the matching window has any defined actions in the config, run them sequentially on the matched window.
// The functionality is taken from the "Dynamic open-float script, for Bitwarden and other windows that set title/app-id late":
// https://github.com/YaLTeR/niri/discussions/1599
func (s *Service) matchWindowAndPerformActions(window *model.Window, existingWindows map[uint64]*model.Window) {
	window.Matched = false
	if existing, ok := existingWindows[window.ID]; ok {
		window.Matched = existing.Matched
	}

	matchedBefore := window.Matched
	window.Matched = false
	var actionConfigs map[string]model.ActionConfig
	for _, r := range s.cfg.GetRules() {
		if r.Type != "window" && r.Type != "" {
			continue
		}
		if r.WindowMatches(*window) {
			window.Matched = true
			if len(r.Actions) > 0 {
				actionConfigs = r.Actions
			}
			break
		}
	}
	if window.Matched && !matchedBefore {
		for actionName, actionConfig := range actionConfigs {
			rawAction := map[string]json.RawMessage{
				actionName: actionConfig.Params,
			}
			for _, a := range action.ParseRawActions(rawAction) {
				// If we have a condition defined, evaluate it, and perform the action if it evaluates to true.
				evaluationResult, err := EvaluateCondition(actionConfig.When, window)
				if err != nil {
					slog.Error("Error in EvaluateCondition", slog.Any("error", err))
				}
				if evaluationResult {
					a = action.HandleDynamicIDs(a, model.PossibleKeys{
						ID:       window.ID,
						WindowID: window.ID,
					})
					if err := s.client.PerformAction(a); err != nil {
						slog.Error("Could not perform action", "action", a.GetName(), "error", err.Error())
					}
				} else {
					slog.Debug("Not doing action", slog.String("name", actionName), slog.Bool("EvaluateCondition", evaluationResult))
				}
			}
		}
	}
}

// matchWorkspaceAndPerformActions updates the workspace struct if it matches the rule as configured in the config file.
//
// If the matching workspace has any defined actions in the config, run them sequentially on the matched workspace.
func (s *Service) matchWorkspaceAndPerformActions(workspace *model.Workspace, existingWorkspaces map[uint64]*model.Workspace) {
	workspace.Matched = false
	if existing, ok := existingWorkspaces[workspace.ID]; ok {
		workspace.Matched = existing.Matched
	}
	matchedBefore := workspace.Matched

	workspace.Matched = false
	var actionConfigs map[string]model.ActionConfig
	for _, r := range s.cfg.GetRules() {
		if r.Type != "workspace" {
			continue
		}
		if r.WorkspaceMatches(*workspace) {
			workspace.Matched = true
			if len(r.Actions) > 0 {
				actionConfigs = r.Actions
			}
			break
		}
	}
	if workspace.Matched && !matchedBefore {
		for actionName, actionConfig := range actionConfigs {
			rawAction := map[string]json.RawMessage{
				actionName: actionConfig.Params,
			}
			for _, a := range action.ParseRawActions(rawAction) {
				// If we have a condition defined, evaluate it, and perform the action if it evaluates to true.
				evaluationResult, err := EvaluateCondition(actionConfig.When, workspace)
				if err != nil {
					slog.Error("Error in EvaluateCondition", slog.Any("error", err))
				}
				if evaluationResult {
					a = action.HandleDynamicIDs(a, model.PossibleKeys{
						ID:             workspace.ID,
						ActiveWindowID: workspace.ActiveWindowID,
						Reference: model.ReferenceKeys{
							ID:    workspace.ID,
							Index: workspace.Idx,
							Name:  workspace.Name,
						},
					})
					if err := s.client.PerformAction(a); err != nil {
						slog.Error("Could not perform action", "action", a.GetName(), "error", err.Error())
					}
				} else {
					slog.Debug(
						"Not performing action",
						slog.String("name", actionName),
						slog.Bool("EvaluateCondition", evaluationResult),
					)
				}
			}
		}
	}
}

// EvaluateCondition evaluates the given condition on the given model.
//
// If the model is a "WindowUrgencyChanged" event, we know that it has a field called Urgent, so
// the condition could be "model.Urgent == true" to run an action only when the event urgency is set.
// Note: The model can be an event, action, window, workspace or any other model.
func EvaluateCondition(condition string, model any) (bool, error) {
	slog.Debug("EvaluateCondition", slog.String("condition", condition))
	// We always evaluate empty conditions to true.
	if condition == "" {
		return true, nil
	}

	env := map[string]any{
		"model": model,
	}
	slog.Debug("EvaluateCondition", slog.Any("model", model))
	program, err := expr.Compile(condition, expr.Env(env))
	if err != nil {
		return false, fmt.Errorf("invalid condition '%s': %w", condition, err)
	}
	result, err := expr.Run(program, env)
	if err != nil {
		return false, fmt.Errorf("error evaluating condition '%s': %w", condition, err)
	}

	boolResult, ok := result.(bool)
	if !ok {
		return false, fmt.Errorf("condition '%s' didn't evaluate to a boolean", condition)
	}

	return boolResult, nil
}
