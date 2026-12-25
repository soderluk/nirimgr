// Package logging sets up application logging.
package logging

import (
	"log/slog"
	"os"
	"path/filepath"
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
// The logLevel is the configured string "DEBUG", "INFO", "WARN", "ERROR", "CRITICAL",
// e.g. "LogLevel": "INFO" in the configuration file.
// Defaults to "DEBUG".
// The logs are both printed on stderr and the log file in ~/.cache/nirimgr/log.json.
func SetupLogger(logLevel string) (*os.File, error) {
	f, err := getLogFile()
	if err != nil {
		return nil, err
	}

	level := parseLogLevel(logLevel)

	stderrHandler := slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: level})
	fileHandler := slog.NewJSONHandler(f, &slog.HandlerOptions{Level: level})
	multiHandler := slog.NewMultiHandler(stderrHandler, fileHandler)

	logger := slog.New(multiHandler)
	slog.SetDefault(logger)

	return f, nil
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
