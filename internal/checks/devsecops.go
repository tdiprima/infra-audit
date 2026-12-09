package checks

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

var commonWebDirs = []string{"/var/www", "/srv", "/opt"}

// CheckExposedEnvFiles looks for .env files in common web-serving directories.
func CheckExposedEnvFiles() Result {
	var found []string
	for _, base := range commonWebDirs {
		if info, err := os.Stat(base); err != nil || !info.IsDir() {
			continue
		}
		// The trailing slash makes WalkDir follow base itself if it is a
		// symlink; symlinks below it are not followed.
		_ = filepath.WalkDir(base+"/", func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil // skip unreadable entries, like os.walk
			}
			if d.Name() == ".env" && !d.IsDir() {
				found = append(found, path)
			}
			return nil
		})
	}

	if len(found) == 0 {
		return result("exposed_env_files", Pass, "No .env files found in common web directories")
	}
	shown := found
	if len(shown) > 5 {
		shown = shown[:5]
	}
	return result("exposed_env_files", Warn,
		fmt.Sprintf("Found %d exposed .env file(s): %s", len(found), strings.Join(shown, ", ")))
}

// CheckOpenPorts counts listening TCP ports.
func CheckOpenPorts() Result {
	var stdout string
	var rc int
	switch system := systemName(); system {
	case "Linux":
		stdout, _, rc = runCommand(defaultTimeout, "ss", "-tlnp")
	case "Darwin":
		stdout, _, rc = runCommand(defaultTimeout, "lsof", "-iTCP", "-sTCP:LISTEN", "-nP")
	default:
		return result("open_ports", Warn, "Open port check not supported on "+system)
	}

	if rc != 0 {
		return result("open_ports", Warn, "Cannot list listening ports")
	}

	lines := splitLines(stdout)
	if len(lines) > 0 {
		lines = lines[1:] // skip header
	}
	count := len(nonBlank(lines))
	if count == 0 {
		return result("open_ports", Pass, "No listening TCP ports found")
	}
	return result("open_ports", Warn, fmt.Sprintf("%d listening TCP port(s) detected", count))
}
