package scratchpad

import (
	"bytes"
	"fmt"
	"log/slog"
	"os/exec"
)

// execCommand is a variable that points to exec.Command, allowing us to mock it in tests.
var execCommand = exec.Command

// runCommand runs the given command with sh and returns the result in bytes.
func runCommand(command string) ([]byte, error) {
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

	slog.Info("runCommand stderr", "stderr", stderr.String())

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
