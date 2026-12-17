package model

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"regexp"
)

// ActionConfig adds support for conditionally run the action.
//
// The "when" field uses the expr module to evaluate the expression, and
// returns a boolean for the condition.
// An example configuration could be:
//
//	{
//		"events": {
//			"WorkspaceActivated": {
//				"FocusWindow": {
//					"when": "model.ID == 3",
//					"ID": 6
//				}
//			}
//		}
//	}
//
// This means that when an event "WorkspaceActivated" happens, we only run the action "FocusWindow"
// if the workspace that was activated has an ID == 3.
type ActionConfig struct {
	// When contains the expression we want to evaluate.
	//
	// "when": "model.ID == 3" for a WorkspaceActivated event, evaluates to true if
	// the workspace that was activated has an ID: 3.
	When string `json:"when,omitempty"`
	// Params contains the rest of the parameters to be defined for the action.
	//
	// NOTE: You don't need to set "params" in your config, but just the fields, i.e. "ID": 6 instead
	// of "Params": {"ID": 6}.
	Params json.RawMessage `json:"-"`
}

// UnmarshalJSON overrides the unmarshaling of an ActionConfig.
//
// We don't want to have the "When" field present in the rawMessage.
func (a *ActionConfig) UnmarshalJSON(data []byte) error {
	// Unmarshal the JSON into a map
	var rawMap map[string]json.RawMessage
	if err := json.Unmarshal(data, &rawMap); err != nil {
		return err
	}

	// Extract the "when" field if it exists
	if whenJSON, ok := rawMap["when"]; ok {
		// Unmarshal the when value (removing quotes)
		var whenStr string
		if err := json.Unmarshal(whenJSON, &whenStr); err != nil {
			return err
		}
		a.When = whenStr

		// Remove the when field from the map
		delete(rawMap, "when")
	}

	// Marshal the map without the when field back to JSON
	cleanJSON, err := json.Marshal(rawMap)
	if err != nil {
		return err
	}

	// Store the cleaned JSON as Params
	a.Params = json.RawMessage(cleanJSON)
	return nil
}

// Config contains the configuration for nirimgr.
type Config struct {
	// LogLevel is the log level to use. One of "DEBUG", "INFO", "WARN", "ERROR" should be used. Defaults to "INFO".
	LogLevel string `json:"logLevel"`
	// Rules contains the rules to match windows, and the actions to perform on them.
	Rules []Rule `json:"rules,omitempty"`
	// ScratchpadWorkspace is the name of the scratchpad workspace. Defaults to "scratchpad".
	//
	// NOTE: The named workspace must be defined in niri config.
	ScratchpadWorkspace string `json:"scratchpadWorkspace,omitempty"`
	// Launcher is the full path to the preferred launcher to use.
	Launcher string `json:"launcher,omitempty"`
	// LauncherOptions are the options to pass to the launcher.
	LauncherOptions string `json:"launcherOptions"`
	// SpawnOrFocus defines the configuration for the spawn-or-focus command.
	SpawnOrFocus SpawnOrFocus `json:"spawnOrFocus"`
	// ShowScratchpadActions lists actions that should be performed on the shown scratchpad window.
	//
	// The `scratch show` command will always run MoveWindowToWorkspace and FocusWindow, but in addition can perform the following actions,
	// e.g. if you want to center the window or resize it or something.
	ShowScratchpadActions map[string]json.RawMessage `json:"showScratchpadActions,omitempty"`
	// Events contains the event types to listen to, and the actions to run on the specified event.
	Events map[string]map[string]ActionConfig `json:"events,omitempty"`
}

// GetRules returns the configured rules.
//
// NOTE: We cannot use the name Rules() because we already define the Rules in the struct.
func (c *Config) GetRules() []Rule {
	var rules []Rule
	rules = append(rules, c.Rules...)
	return rules
}

// SpawnOrFocus defines the rules and commands to run for the spawn-or-focus command.
type SpawnOrFocus struct {
	Rules []Rule `json:"rules,omitempty"`
	// Command is the command to spawn for the spawnOrFocus command.
	Commands map[string][]string `json:"commands,omitempty"`
}

// Command returns the specified command to run for the given key.
func (s *SpawnOrFocus) Command(key string) ([]string, error) {
	command, ok := s.Commands[key]
	if !ok {
		return nil, fmt.Errorf("could not read command for %s", key)
	}
	return command, nil
}

// Match is used to match a window.
type Match struct {
	// Title matches the title of the window. Used only for rules with type "window".
	Title string `json:"title,omitempty"`
	// AppID matches the app-id of the window. Used only for rules with type "window".
	AppID string `json:"appId,omitempty"`
	// Name is used for rule types "workspace" to match on the workspace name.
	Name string `json:"name,omitempty"`
	// Output is used for rule types "workspace" to match on the workspace output name.
	Output string `json:"output,omitempty"`
}

// WindowMatches checks if the window matches the specified rule match.
func (m Match) WindowMatches(window Window) bool {
	if m.Title == "" && m.AppID == "" {
		slog.Debug("Title and AppID empty for window", "window", window.ID)
		return false
	}
	matched := true

	if m.Title != "" {
		titleMatch, err := regexp.MatchString(m.Title, window.Title)
		if err != nil {
			slog.Error("Could not match title", "error", err.Error())
			return false
		}
		matched = matched && titleMatch
	}
	if m.AppID != "" {
		appMatch, err := regexp.MatchString(m.AppID, window.AppID)
		if err != nil {
			slog.Error("Could not match AppID", "error", err.Error())
			return false
		}
		matched = matched && appMatch
	}

	return matched
}

// WorkspaceMatches checks if the workspace matches the specified rule match.
func (m Match) WorkspaceMatches(workspace Workspace) bool {
	if m.Name == "" && m.Output == "" {
		slog.Debug("Name and Output empty for workspace", "workspace", workspace.ID)
		return false
	}
	matched := true

	if m.Name != "" {
		titleMatch, err := regexp.MatchString(m.Name, workspace.Name)
		if err != nil {
			slog.Error("Could not match Name", "error", err.Error())
			return false
		}
		matched = matched && titleMatch
	}
	if m.Output != "" {
		appMatch, err := regexp.MatchString(m.Output, workspace.Output)
		if err != nil {
			slog.Error("Could not match Output", "error", err.Error())
			return false
		}
		matched = matched && appMatch
	}

	return matched
}

// Rule contains the matches, excludes and actions for a window.
type Rule struct {
	// Type is the type of object we want to match, e.g. window or workspace. Defaults to window.
	Type string `json:"type"`
	// Match list of matches to target a window.
	Match []Match `json:"match,omitempty"`
	// Exclude list of matches to target a window, to be excluded from the match.
	Exclude []Match `json:"exclude,omitempty"`
	// Actions defines the action to do on the matching window.
	//
	// This is a json.RawMessage on purpose, since we need to
	// dynamically create the action struct.
	Actions map[string]ActionConfig `json:"actions,omitempty"`
}

// WindowMatches checks if the window matches the given rule.
func (r Rule) WindowMatches(window Window) bool {
	if r.Type != "window" && r.Type != "" {
		return false
	}

	if len(r.Match) > 0 {
		matched := false
		for _, m := range r.Match {
			if m.WindowMatches(window) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	for _, m := range r.Exclude {
		if m.WindowMatches(window) {
			return false
		}
	}
	return true
}

// WorkspaceMatches checks if the workspace matches the given rule.
func (r *Rule) WorkspaceMatches(workspace Workspace) bool {
	if r.Type != "workspace" {
		return false
	}

	if len(r.Match) > 0 {
		matched := false
		for _, m := range r.Match {
			if m.WorkspaceMatches(workspace) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	for _, m := range r.Exclude {
		if m.WorkspaceMatches(workspace) {
			return false
		}
	}
	return true
}

// ReferenceKeys contains the possible keys a WorkspaceReferenceArg can have.
//
// This is used when setting the reference dynamically on matching workspaces.
type ReferenceKeys struct {
	ID    uint64
	Index uint8
	Name  string
}

// PossibleKeys contains the possible keys an action could have.
//
// This is used when setting the action IDs dynamically during matching of windows.
type PossibleKeys struct {
	ID             uint64
	WindowID       uint64
	ActiveWindowID uint64
	WorkspaceID    uint64
	Index          uint8
	Reference      ReferenceKeys
}
