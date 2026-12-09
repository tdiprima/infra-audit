package checks

import (
	"bufio"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"time"
)

const packageTimeout = 60 * time.Second

// CheckOutdatedPackages checks for outdated system packages.
func CheckOutdatedPackages() Result {
	switch system := systemName(); system {
	case "Linux":
		return checkLinuxPackages()
	case "Darwin":
		return checkMacOSPackages()
	default:
		return result("outdated_packages", Warn, "Package check not supported on "+system)
	}
}

func checkLinuxPackages() Result {
	switch detectLinuxPackageManager() {
	case "apt":
		return checkAptPackages()
	case "dnf":
		return checkRPMPackages("dnf")
	case "yum":
		return checkRPMPackages("yum")
	default:
		return result("outdated_packages", Warn, "No supported package manager found")
	}
}

func checkAptPackages() Result {
	stdout, _, rc := runCommand(packageTimeout, "apt", "list", "--upgradable")
	if rc != 0 {
		return result("outdated_packages", Warn, "Unable to check updates (apt)")
	}
	var names []string
	for _, line := range nonBlank(splitLines(stdout)) {
		if strings.Contains(strings.ToLower(line), "[upgradable") {
			names = append(names, strings.SplitN(line, "/", 2)[0])
		}
	}
	if len(names) == 0 {
		return result("outdated_packages", Pass, "All packages up to date (apt)")
	}
	slog.Info("Outdated packages", "packages", strings.Join(names, ", "))
	return result("outdated_packages", Warn, fmt.Sprintf("%d package(s) outdated (apt)", len(names)))
}

// checkRPMPackages checks for updates via dnf or yum. check-update exits
// 100 when updates are available.
func checkRPMPackages(manager string) Result {
	stdout, _, rc := runCommand(packageTimeout, manager, "check-update", "--quiet")
	if rc != 0 && rc != 100 {
		return result("outdated_packages", Warn, fmt.Sprintf("Unable to check updates (%s)", manager))
	}
	count := 0
	for _, line := range nonBlank(splitLines(stdout)) {
		if !strings.HasPrefix(line, "Obsoleting") {
			count++
		}
	}
	if count == 0 {
		return result("outdated_packages", Pass, fmt.Sprintf("All packages up to date (%s)", manager))
	}
	return result("outdated_packages", Warn, fmt.Sprintf("%d package(s) outdated (%s)", count, manager))
}

// detectLinuxPackageManager returns "apt", "dnf", "yum" or "".
func detectLinuxPackageManager() string {
	has := func(name string) bool {
		_, err := exec.LookPath(name)
		return err == nil
	}
	exists := func(path string) bool {
		_, err := os.Stat(path)
		return err == nil
	}
	hasApt, hasDnf, hasYum := has("apt"), has("dnf"), has("yum")
	rpm := func() string {
		if hasDnf {
			return "dnf"
		}
		if hasYum {
			return "yum"
		}
		return ""
	}

	// Strong distro markers first.
	if exists("/etc/debian_version") && hasApt {
		return "apt"
	}
	if exists("/etc/redhat-release") {
		if m := rpm(); m != "" {
			return m
		}
	}

	ids := readOSReleaseIDs("/etc/os-release")
	anyOf := func(names ...string) bool {
		for _, n := range names {
			if ids[n] {
				return true
			}
		}
		return false
	}
	if anyOf("debian", "ubuntu", "linuxmint", "pop", "kali") && hasApt {
		return "apt"
	}
	if anyOf("rhel", "fedora", "centos", "rocky", "almalinux", "ol", "amzn") {
		if m := rpm(); m != "" {
			return m
		}
	}

	// Generic fallback if distro hints are missing.
	if hasApt {
		return "apt"
	}
	return rpm()
}

// readOSReleaseIDs reads the ID and ID_LIKE values from an os-release file.
func readOSReleaseIDs(path string) map[string]bool {
	ids := map[string]bool{}
	f, err := os.Open(path)
	if err != nil {
		return ids
	}
	defer f.Close()

	clean := func(v string) string {
		return strings.ToLower(strings.Trim(strings.TrimSpace(v), `"`))
	}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if v, ok := strings.CutPrefix(line, "ID="); ok {
			ids[clean(v)] = true
		} else if v, ok := strings.CutPrefix(line, "ID_LIKE="); ok {
			for _, id := range strings.Fields(clean(v)) {
				ids[id] = true
			}
		}
	}
	return ids
}

func checkMacOSPackages() Result {
	stdout, _, rc := runCommand(packageTimeout, "brew", "outdated", "--quiet")
	if rc != 0 {
		return result("outdated_packages", Warn, "Homebrew not available")
	}
	count := len(nonBlank(splitLines(stdout)))
	if count == 0 {
		return result("outdated_packages", Pass, "All Homebrew packages up to date")
	}
	return result("outdated_packages", Warn, fmt.Sprintf("%d Homebrew package(s) outdated", count))
}
