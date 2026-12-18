package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// testLoader returns a Loader whose home directory is a fresh temp dir,
// and moves the test into another fresh temp dir so ./config/ starts empty.
func testLoader(t *testing.T) (*Loader, string) {
	t.Helper()
	t.Chdir(t.TempDir())
	home := t.TempDir()
	return &Loader{userHomeDir: func() (string, error) { return home, nil }}, home
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("could not create directory: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("could not write file: %v", err)
	}
}

func TestNewLoader(t *testing.T) {
	if NewLoader().userHomeDir == nil {
		t.Fatal("NewLoader did not set userHomeDir")
	}
}

func TestLoad_LocalFile(t *testing.T) {
	l, home := testLoader(t)
	writeFile(t, filepath.Join("config", "test_config.json"), `{"logLevel":"debug"}`)
	// The local file wins over the home one.
	writeFile(t, filepath.Join(home, ".config", "nirimgr", "test_config.json"), `{"logLevel":"info"}`)

	cfg, err := l.Load("test_config.json")
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.LogLevel != "debug" {
		t.Errorf("Unexpected config: %+v", cfg)
	}
}

func TestLoad_HomeFallback(t *testing.T) {
	l, home := testLoader(t)
	writeFile(t, filepath.Join(home, ".config", "nirimgr", "test_config.json"), `{"logLevel":"info"}`)

	cfg, err := l.Load("test_config.json")
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.LogLevel != "info" {
		t.Errorf("Unexpected config: %+v", cfg)
	}
}

func TestLoad_Missing(t *testing.T) {
	l, _ := testLoader(t)
	cfg, err := l.Load("test_config.json")
	if err == nil || cfg != nil {
		t.Errorf("expected error for missing config, got cfg=%+v err=%v", cfg, err)
	}
}

func TestLoad_InvalidFilename(t *testing.T) {
	l, _ := testLoader(t)
	if _, err := l.Load("settings.yaml"); err == nil {
		t.Error("expected error for invalid filename")
	}
}

func TestLoad_InvalidJSON(t *testing.T) {
	l, _ := testLoader(t)
	writeFile(t, filepath.Join("config", "test_config.json"), `{"logLevel":`)
	if _, err := l.Load("test_config.json"); err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestLoad_HomeDirError(t *testing.T) {
	t.Chdir(t.TempDir())
	want := errors.New("no home")
	l := &Loader{userHomeDir: func() (string, error) { return "", want }}
	if _, err := l.Load("test_config.json"); !errors.Is(err, want) {
		t.Errorf("got %v, want %v", err, want)
	}
}
