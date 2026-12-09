package checks

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
)

const sshdConfig = "/etc/ssh/sshd_config"

// readSSHDConfig returns the contents of sshd_config, or false if unreadable.
func readSSHDConfig() (string, bool) {
	info, err := os.Stat(sshdConfig)
	if err != nil || !info.Mode().IsRegular() {
		return "", false
	}
	data, err := os.ReadFile(sshdConfig)
	if err != nil {
		slog.Warn("Cannot read sshd_config", "path", sshdConfig, "error", err)
		return "", false
	}
	return string(data), true
}

// findDirective returns the lowercased value of the last uncommented
// occurrence of directive, or "" if it is not set.
func findDirective(configText, directive string) string {
	value := ""
	for _, line := range splitLines(configText) {
		stripped := strings.TrimSpace(line)
		if stripped == "" || strings.HasPrefix(stripped, "#") {
			continue
		}
		parts := strings.Fields(stripped)
		if len(parts) >= 2 && strings.EqualFold(parts[0], directive) {
			value = strings.ToLower(parts[1])
		}
	}
	return value
}

// CheckSSHRootLogin checks whether SSH root login is disabled.
func CheckSSHRootLogin() Result {
	config, ok := readSSHDConfig()
	if !ok {
		return result("ssh_root_login", Warn, "Cannot read sshd_config")
	}
	switch value := findDirective(config, "PermitRootLogin"); value {
	case "", "prohibit-password", "no":
		return result("ssh_root_login", Pass, "SSH root login disabled")
	default:
		return result("ssh_root_login", Fail, fmt.Sprintf("SSH root login is set to '%s'", value))
	}
}

// CheckSSHPasswordAuth checks whether SSH password authentication is disabled.
func CheckSSHPasswordAuth() Result {
	config, ok := readSSHDConfig()
	if !ok {
		return result("ssh_password_auth", Warn, "Cannot read sshd_config")
	}
	value := findDirective(config, "PasswordAuthentication")
	if value == "no" {
		return result("ssh_password_auth", Pass, "SSH password authentication disabled")
	}
	status := Warn
	if value == "yes" {
		status = Fail
	}
	display := value
	if display == "" {
		display = "not set (defaults vary)"
	}
	return result("ssh_password_auth", status, "SSH password authentication: "+display)
}
