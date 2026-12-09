package checks

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"os/exec"
	"strings"
	"time"
)

const defaultTimeout = 30 * time.Second

// runCommand runs a command without a shell and returns stdout, stderr and
// the exit code. If the command is missing or times out, it returns empty
// stdout and exit code -1.
func runCommand(timeout time.Duration, name string, args ...string) (string, string, int) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, name, args...)
	cmd.WaitDelay = time.Second
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		slog.Warn("Command timed out", "command", strings.Join(append([]string{name}, args...), " "))
		return "", "command timed out", -1
	}
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return stdout.String(), stderr.String(), exitErr.ExitCode()
		}
		if errors.Is(err, exec.ErrNotFound) || errors.Is(err, fs.ErrNotExist) {
			slog.Debug("Command not found", "command", name)
			return "", name + ": command not found", -1
		}
		return "", err.Error(), -1
	}
	return stdout.String(), stderr.String(), 0
}
