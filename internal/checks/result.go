// Package checks implements the individual infra-audit host checks.
package checks

import (
	"runtime"
	"strings"
)

// Status is the outcome of a single check.
type Status string

// Possible check outcomes.
const (
	Pass Status = "pass"
	Warn Status = "warn"
	Fail Status = "fail"
)

// Result is the standardized outcome of a check.
type Result struct {
	Name    string `json:"name"`
	Status  Status `json:"status"`
	Message string `json:"message"`
}

// Check is a named audit check.
type Check struct {
	Name string
	Run  func() Result
}

// All lists every check, in the order they are run and reported.
var All = []Check{
	{"check_ssh_root_login", CheckSSHRootLogin},
	{"check_ssh_password_auth", CheckSSHPasswordAuth},
	{"check_firewall_status", CheckFirewallStatus},
	{"check_open_ports", CheckOpenPorts},
	{"check_disk_usage", CheckDiskUsage},
	{"check_memory_usage", CheckMemoryUsage},
	{"check_zombie_processes", CheckZombieProcesses},
	{"check_service_failures", CheckServiceFailures},
	{"check_docker_socket", CheckDockerSocket},
	{"check_docker_configs", CheckDockerConfigs},
	{"check_exposed_env_files", CheckExposedEnvFiles},
	{"check_outdated_packages", CheckOutdatedPackages},
}

func result(name string, status Status, message string) Result {
	return Result{Name: name, Status: status, Message: message}
}

// systemName returns a display name for the OS, like Python's platform.system().
func systemName() string {
	switch runtime.GOOS {
	case "linux":
		return "Linux"
	case "darwin":
		return "Darwin"
	case "windows":
		return "Windows"
	case "freebsd":
		return "FreeBSD"
	case "openbsd":
		return "OpenBSD"
	case "netbsd":
		return "NetBSD"
	default:
		return runtime.GOOS
	}
}

// splitLines splits text into lines the way Python's str.splitlines does
// for "\n" and "\r\n" endings: no trailing empty element.
func splitLines(s string) []string {
	s = strings.TrimSuffix(s, "\n")
	if s == "" {
		return nil
	}
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimSuffix(l, "\r")
	}
	return lines
}

// nonBlank returns the lines that contain something other than whitespace.
func nonBlank(lines []string) []string {
	var out []string
	for _, l := range lines {
		if strings.TrimSpace(l) != "" {
			out = append(out, l)
		}
	}
	return out
}
