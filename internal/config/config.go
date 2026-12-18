// Package config loads the nirimgr configuration.
//
// See an example configuration in the README.md.
package config

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/soderluk/nirimgr/internal/domain/model"
)

// Loader reads the nirimgr configuration from disk.
type Loader struct {
	// userHomeDir returns the user's home directory. Replaced in tests.
	userHomeDir func() (string, error)
}

// NewLoader returns a Loader that looks up the user's real home directory.
func NewLoader() *Loader {
	return &Loader{userHomeDir: os.UserHomeDir}
}

// Load reads and decodes the given configuration file.
//
// The file is first looked up in ./config/ (e.g. when running with go run),
// then in ~/.config/nirimgr/.
func (l *Loader) Load(filename string) (*model.Config, error) {
	f, err := l.open(filename)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := f.Close(); err != nil {
			slog.Error("Could not close config file", "error", err.Error())
		}
	}()

	var c model.Config
	if err := json.NewDecoder(f).Decode(&c); err != nil {
		return nil, fmt.Errorf("decode config %s: %w", f.Name(), err)
	}
	slog.Debug("Configured", "config", c)
	return &c, nil
}

// open returns the configuration file, preferring ./config/ over ~/.config/nirimgr/.
func (l *Loader) open(filename string) (*os.File, error) {
	if !strings.Contains(filename, "config.json") {
		return nil, fmt.Errorf("invalid configuration filename %q, want *config.json", filename)
	}
	f, err := os.Open(filepath.Join("config", filename)) // #nosec G304
	if err == nil {
		return f, nil
	}
	homeDir, err := l.userHomeDir()
	if err != nil {
		return nil, err
	}
	return os.Open(filepath.Join(homeDir, ".config", "nirimgr", filename)) // #nosec G304
}
