package checks

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	diskWarnPercent = 80
	diskFailPercent = 90
	memWarnPercent  = 85
	memFailPercent  = 95
)

// CheckDiskUsage checks root partition disk usage.
func CheckDiskUsage() Result {
	percent, err := diskUsagePercent("/")
	if err != nil {
		return result("disk_usage", Warn, "Cannot determine disk usage: "+err.Error())
	}
	switch {
	case percent >= diskFailPercent:
		return result("disk_usage", Fail, fmt.Sprintf("Disk usage critical: %.0f%%", percent))
	case percent >= diskWarnPercent:
		return result("disk_usage", Warn, fmt.Sprintf("Disk usage high: %.0f%%", percent))
	default:
		return result("disk_usage", Pass, fmt.Sprintf("Disk usage normal: %.0f%%", percent))
	}
}

// CheckMemoryUsage checks system memory usage via free (Linux) or vm_stat (macOS).
func CheckMemoryUsage() Result {
	if stdout, _, rc := runCommand(defaultTimeout, "free", "-m"); rc == 0 {
		return parseFreeOutput(stdout)
	}
	if stdout, _, rc := runCommand(defaultTimeout, "vm_stat"); rc == 0 {
		return parseVMStat(stdout)
	}
	return result("memory_usage", Warn, "Cannot determine memory usage")
}

// parseFreeOutput parses Linux `free -m` output.
func parseFreeOutput(stdout string) Result {
	for _, line := range splitLines(stdout) {
		if !strings.HasPrefix(strings.ToLower(line), "mem:") {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) < 3 {
			continue
		}
		total, err1 := strconv.Atoi(parts[1])
		used, err2 := strconv.Atoi(parts[2])
		if err1 == nil && err2 == nil && total > 0 {
			return memoryResult(float64(used) / float64(total) * 100)
		}
	}
	return result("memory_usage", Warn, "Could not parse memory info")
}

// parseVMStat parses macOS `vm_stat` output to estimate memory usage.
func parseVMStat(stdout string) Result {
	stats := map[string]int{}
	for _, line := range splitLines(stdout) {
		if strings.Contains(line, "page size of") {
			continue
		}
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		n, err := strconv.Atoi(strings.TrimRight(strings.TrimSpace(val), "."))
		if err == nil {
			stats[strings.TrimSpace(key)] = n
		}
	}

	active := stats["Pages active"]
	wired := stats["Pages wired down"]
	total := stats["Pages free"] + active + stats["Pages inactive"] + stats["Pages speculative"] + wired
	if total > 0 {
		return memoryResult(float64(active+wired) / float64(total) * 100)
	}
	return result("memory_usage", Warn, "Could not parse vm_stat")
}

func memoryResult(percent float64) Result {
	switch {
	case percent >= memFailPercent:
		return result("memory_usage", Fail, fmt.Sprintf("Memory usage critical: %.0f%%", percent))
	case percent >= memWarnPercent:
		return result("memory_usage", Warn, fmt.Sprintf("Memory usage high: %.0f%%", percent))
	default:
		return result("memory_usage", Pass, fmt.Sprintf("Memory usage normal: %.0f%%", percent))
	}
}

// CheckZombieProcesses checks for zombie processes.
func CheckZombieProcesses() Result {
	stdout, _, rc := runCommand(defaultTimeout, "ps", "aux")
	if rc != 0 {
		return result("zombie_processes", Warn, "Cannot list processes")
	}
	count := countZombies(stdout)
	if count == 0 {
		return result("zombie_processes", Pass, "No zombie processes")
	}
	return result("zombie_processes", Warn, fmt.Sprintf("%d zombie process(es) found", count))
}

// countZombies counts `ps aux` rows whose STAT column starts with Z
// (it may carry modifiers such as "Z+" or "Zs").
func countZombies(psOutput string) int {
	count := 0
	for _, line := range splitLines(psOutput) {
		if f := strings.Fields(line); len(f) > 7 && strings.HasPrefix(f[7], "Z") {
			count++
		}
	}
	return count
}

// CheckServiceFailures checks for failed systemd services.
func CheckServiceFailures() Result {
	stdout, _, rc := runCommand(defaultTimeout, "systemctl", "--failed", "--no-pager", "--no-legend")
	if rc != 0 {
		return result("service_failures", Warn, "systemctl not available (non-systemd host)")
	}
	count := len(nonBlank(splitLines(stdout)))
	if count == 0 {
		return result("service_failures", Pass, "No failed services")
	}
	return result("service_failures", Fail, fmt.Sprintf("%d failed service(s)", count))
}
