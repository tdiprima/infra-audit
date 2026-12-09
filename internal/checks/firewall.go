package checks

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// CheckFirewallStatus checks whether a firewall is active on the system.
func CheckFirewallStatus() Result {
	switch system := systemName(); system {
	case "Linux":
		return checkLinuxFirewall()
	case "Darwin":
		return checkMacOSFirewall()
	default:
		return result("firewall", Warn, "Firewall check not supported on "+system)
	}
}

// findCommand locates a command in the sbin directories, then on PATH.
func findCommand(name string) string {
	for _, dir := range []string{"/usr/sbin", "/sbin"} {
		candidate := filepath.Join(dir, name)
		if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() {
			return candidate
		}
	}
	if path, err := exec.LookPath(name); err == nil {
		return path
	}
	return ""
}

// ufwActive reports whether `ufw status` output says the firewall is active.
// It reads the "Status:" line, since "inactive" contains "active".
func ufwActive(stdout string) bool {
	for _, line := range splitLines(stdout) {
		l := strings.ToLower(strings.TrimSpace(line))
		if state, ok := strings.CutPrefix(l, "status:"); ok {
			return strings.TrimSpace(state) == "active"
		}
	}
	return false
}

func checkLinuxFirewall() Result {
	if ufw := findCommand("ufw"); ufw != "" {
		stdout, _, rc := runCommand(defaultTimeout, ufw, "status")
		if rc != 0 {
			return result("firewall", Warn, "ufw found but could not query status (try running as root)")
		}
		if ufwActive(stdout) {
			return result("firewall", Pass, "Firewall active (ufw)")
		}
		return result("firewall", Fail, "Firewall inactive (ufw)")
	}

	if iptables := findCommand("iptables"); iptables != "" {
		stdout, _, rc := runCommand(defaultTimeout, iptables, "-L", "-n")
		if rc != 0 {
			return result("firewall", Warn, "iptables found but could not query rules (try running as root)")
		}
		for _, line := range splitLines(stdout) {
			if line != "" && !strings.HasPrefix(line, "Chain") && !strings.HasPrefix(line, "target") {
				return result("firewall", Pass, "Firewall rules found (iptables)")
			}
		}
		return result("firewall", Warn, "iptables present but no rules configured")
	}

	return result("firewall", Warn, "No firewall tool found (ufw/iptables)")
}

func checkMacOSFirewall() Result {
	stdout, _, rc := runCommand(defaultTimeout,
		"/usr/libexec/ApplicationFirewall/socketfilterfw", "--getglobalstate")
	if rc != 0 {
		return result("firewall", Warn, "Could not determine macOS firewall status")
	}
	if strings.Contains(strings.ToLower(stdout), "enabled") {
		return result("firewall", Pass, "Firewall active (macOS)")
	}
	return result("firewall", Fail, "Firewall disabled (macOS)")
}
