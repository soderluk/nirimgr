// Package common contains commonly used functions.
package common

import (
	"bytes"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"

	"github.com/soderluk/nirimgr/config"
	"github.com/soderluk/nirimgr/models"
)

func getLogFile() (*os.File, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	err = os.MkdirAll(filepath.Join(homeDir, ".cache", "nirimgr"), 0o750)
	if err != nil {
		return nil, err
	}

	f, err := os.OpenFile(
		filepath.Join(homeDir, ".cache", "nirimgr", "log.json"),
		os.O_APPEND|os.O_CREATE|os.O_WRONLY,
		0o600,
	) // #nosec: G304
	if err != nil {
		return nil, err
	}
	return f, nil
}

// SetupLogger sets up the logging for the application.
//
// The log level can be defined as the string "DEBUG", "INFO", "WARN", "ERROR", "CRITICAL"
// in the configuration file. E.g. "LogLevel": "INFO".
// Defaults to "DEBUG".
// The logs are both printed on stderr and the log file in ~/.cache/nirimgr/log.json.
func SetupLogger() (*os.File, error) {
	f, err := getLogFile()
	if err != nil {
		return nil, err
	}

	logLevel := parseLogLevel(config.Config.LogLevel)

	stderrHandler := slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: logLevel})
	fileHandler := slog.NewJSONHandler(f, &slog.HandlerOptions{Level: logLevel})
	multiHandler := slog.NewMultiHandler(stderrHandler, fileHandler)

	logger := slog.New(multiHandler)
	slog.SetDefault(logger)

	return f, nil
}

// Repr returns the name of the given model.
//
// This can be used to print out the model name.
func Repr(model any) string {
	if model == nil {
		return ""
	}

	t := reflect.TypeOf(model)
	// nolint:govet
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	name := t.Name()

	if name == "" {
		name = t.String()
	}

	return name
}

// parseLogLevel parses the given log level string to slog log level.
func parseLogLevel(level string) slog.Level {
	switch level {
	case "DEBUG":
		return slog.LevelDebug
	case "INFO":
		return slog.LevelInfo
	case "WARN":
		return slog.LevelWarn
	case "ERROR":
		return slog.LevelError
	default:
		return slog.LevelDebug
	}
}

// SetUintField is a helper function to set a uint64 field dynamically if present.
//
// Note that if the field already has a value, we don't want to override it.
func SetUintField(field reflect.Value, fieldName string, val any) {
	f := field.FieldByName(fieldName)
	slog.Debug("SetUintField", "field", field, "fieldName", fieldName, "value", val)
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

// SetStringField is a helper function to set a string field dynamically if present.
func SetStringField(field reflect.Value, fieldName string, val string) {
	f := field.FieldByName(fieldName)
	slog.Debug("SetStringField", "field", field, "fieldName", fieldName, "value", val)
	if f.IsValid() && f.CanSet() && f.Kind() == reflect.String {
		if f.String() == "" {
			f.SetString(val)
		}
	}
}

// FilterWindows returns a slice of window models depending on the filtering function.
func FilterWindows(windows []*models.Window, f func(*models.Window) bool) []*models.Window {
	w := make([]*models.Window, 0)
	for _, e := range windows {
		if f(e) {
			w = append(w, e)
		}
	}

	return w
}

// FilterWindowsChain is a chainable function, you can use .First() to get the first window in the slice.
func FilterWindowsChain(windows []*models.Window, f func(*models.Window) bool) models.WindowSlice {
	return models.WindowSlice{Windows: FilterWindows(windows, f)}
}

// FilterWorkspaces returns a slice of workspace models depending on the filtering function.
func FilterWorkspaces(workspaces []*models.Workspace, f func(*models.Workspace) bool) []*models.Workspace {
	w := make([]*models.Workspace, 0)
	for _, e := range workspaces {
		if f(e) {
			w = append(w, e)
		}
	}

	return w
}

// FilterWorkspacesChain is a chainable function, you can use .First() to get the first workspace in the slice.
func FilterWorkspacesChain(workspaces []*models.Workspace, f func(*models.Workspace) bool) models.WorkspaceSlice {
	return models.WorkspaceSlice{Workspaces: FilterWorkspaces(workspaces, f)}
}

// FilterOutputs returns a slice of output models depending on the filtering function.
func FilterOutputs(outputs []*models.Output, f func(*models.Output) bool) []*models.Output {
	o := make([]*models.Output, 0)

	for _, e := range outputs {
		if f(e) {
			o = append(o, e)
		}
	}

	return o
}

// FilterOutputsChain is a chainable function, you can use .First() to get the first output in the slice.
func FilterOutputsChain(outputs []*models.Output, f func(*models.Output) bool) models.OutputSlice {
	return models.OutputSlice{Outputs: FilterOutputs(outputs, f)}
}

// execCommand is a variable that points to exec.Command, allowing us to mock it in tests.
var execCommand = exec.Command

// RunCommand runs the given command with sh and returns the result in bytes.
func RunCommand(command string) ([]byte, error) {
	// Validate the command before executing.
	if err := validateCommand(command); err != nil {
		return nil, err
	}

	cmd := execCommand("sh", "-c", command)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return nil, fmt.Errorf("%w: %s", err, stderr.String())
	}

	slog.Info("RunCommand stderr", "stderr", stderr.String())

	return stdout.Bytes(), nil
}

// validateCommand checks the command for common dangerous patterns.
func validateCommand(command string) error {
	patterns := []string{
		"rm -rf",
		"rm -fr",
		"rm / -rf",
		"rm / -fr",
		"> /dev/sda",
		"dd if=",
		"mkfs",
		"shred",
		":(){ :|:& };:",
		"fork()",
		"chmod -R 777",
		"chown -R",
		"sudo rm",
		"sudo dd",
		"sudo mkfs",
		"> /etc/",
		"> /boot/",
		"> /sys/",
		"format c:",
		"del /f /s /q",
	}

	for _, pattern := range patterns {
		if bytes.Contains([]byte(command), []byte(pattern)) {
			return fmt.Errorf("potentially dangerous command detected: contains '%s'", pattern)
		}
	}

	// Block commands that contains sudo or su for privilege escalation
	trimmed := bytes.TrimSpace([]byte(command))
	if bytes.Contains(trimmed, []byte("sudo ")) || bytes.Contains(trimmed, []byte("su ")) {
		return fmt.Errorf("privilege escalation commands (sudo/su) are not allowed")
	}

	return nil
}
