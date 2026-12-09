package checks

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"strings"
)

const (
	dockerSocket = "/var/run/docker.sock"
	dockerDaemon = "/etc/docker/daemon.json"
)

// CheckDockerSocket checks whether the Docker socket is world-readable or -writable.
func CheckDockerSocket() Result {
	info, err := os.Stat(dockerSocket)
	if errors.Is(err, fs.ErrPermission) {
		return result("docker_socket", Warn, "Cannot stat Docker socket (permission denied)")
	}
	if err != nil {
		return result("docker_socket", Pass, "Docker socket not present")
	}
	if info.Mode().Perm()&0o006 != 0 {
		return result("docker_socket", Warn, "Docker socket is world-accessible")
	}
	return result("docker_socket", Pass, "Docker socket permissions OK")
}

// CheckDockerConfigs checks for an insecure Docker daemon configuration.
func CheckDockerConfigs() Result {
	if info, err := os.Stat(dockerDaemon); err != nil || !info.Mode().IsRegular() {
		return result("docker_config", Pass, "No Docker daemon.json found")
	}

	data, err := os.ReadFile(dockerDaemon)
	var config map[string]any
	if err == nil {
		err = json.Unmarshal(data, &config)
	}
	if err != nil {
		return result("docker_config", Warn, "Cannot parse Docker daemon.json: "+err.Error())
	}

	if issues := dockerConfigIssues(config); len(issues) > 0 {
		return result("docker_config", Warn, "Docker config issues: "+strings.Join(issues, "; "))
	}
	return result("docker_config", Pass, "Docker daemon config looks good")
}

// dockerConfigIssues lists insecure settings in a parsed daemon.json.
func dockerConfigIssues(config map[string]any) []string {
	var issues []string
	// icc and userland-proxy default to true when absent.
	if v, ok := config["icc"]; !ok || v == true {
		issues = append(issues, "inter-container communication enabled")
	}
	if v, ok := config["userland-proxy"]; !ok || v == true {
		issues = append(issues, "userland-proxy enabled")
	}
	if !truthy(config["no-new-privileges"]) {
		issues = append(issues, "no-new-privileges not set")
	}
	return issues
}

// truthy mirrors Python truthiness for decoded JSON values.
func truthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case float64:
		return x != 0
	case string:
		return x != ""
	case []any:
		return len(x) > 0
	case map[string]any:
		return len(x) > 0
	default:
		return true
	}
}
