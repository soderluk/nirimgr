// Package main handles the commands that nirimgr supports.
//
// Currently supports the following commands:
//
// # events
//
// The events command
//
//	nirimgr events
//
// listens on the niri event-stream, and reacts
// to specified events. You need to configure the rules in the config.json file.
// It supports the same matching on windows as the niri config window-rule. Specify
// matches and excludes containing the title or appId of the window you want to match.
// Then provide which actions you want to do on the matched window, e.g. MoveWindowToFloating
// will move the matched window to floating.
//
// # scratch
//
// The scratch command
//
//	nirimgr scratch [move|show]
//
// takes one argument, either `move` or `show`. Move will move the
// currently focused window to the scratchpad workspace. Show will take the last window
// on the scratchpad workspace, and move it to the currently focused workspace.
//
// # list
//
// The list command
//
//	nirimgr list
//
// lists all the available actions and events defined in nirimgr.
package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/soderluk/nirimgr/internal/cli"
	"github.com/soderluk/nirimgr/internal/config"
	"github.com/soderluk/nirimgr/internal/logging"
)

func main() {
	os.Exit(run())
}

// run sets up config and logging, executes the CLI and returns the exit code.
// It is separate from main so deferred cleanup runs before os.Exit.
func run() int {
	cfg, err := config.NewLoader().Load("config.json")
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to load config:", err)
		return 1
	}
	f, err := logging.SetupLogger(cfg.LogLevel)
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to set up logging:", err)
		return 1
	}
	defer func() {
		if err := f.Close(); err != nil {
			slog.Error("Could not close log file", "error", err.Error())
		}
	}()
	// Cobra has already printed the error; only the exit status is left to set.
	if err := cli.Execute(cfg); err != nil {
		return 1
	}
	return 0
}
