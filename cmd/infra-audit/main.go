// Command infra-audit audits Linux/macOS servers for security and
// reliability issues.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/tdiprima/infra-audit/internal/checks"
)

const version = "0.1.0"

var statusIcons = map[checks.Status]string{
	checks.Pass: "✔️",
	checks.Warn: "⚠️",
	checks.Fail: "❌",
}

const usage = `Usage: infra-audit [OPTIONS] COMMAND [ARGS]...

  Audit Linux/macOS servers for security and reliability issues.

Options:
  --version  Show the version and exit.
  --help     Show this message and exit.

Commands:
  scan  Run all audit checks against the current host.
`

const scanUsage = `Usage: infra-audit scan [OPTIONS]

  Run all audit checks against the current host.

Options:
  --json, --json-output  Output results as JSON for CI/CD integration.
  --help                 Show this message and exit.
`

func main() {
	setupLogging()
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func setupLogging() {
	level := slog.LevelWarn
	switch strings.ToUpper(os.Getenv("INFRA_AUDIT_LOG_LEVEL")) {
	case "DEBUG":
		level = slog.LevelDebug
	case "INFO":
		level = slog.LevelInfo
	case "ERROR":
		level = slog.LevelError
	case "CRITICAL", "FATAL":
		level = slog.LevelError + 4
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stdout, usage)
		return 0
	}
	switch args[0] {
	case "--version", "-version":
		fmt.Fprintf(stdout, "infra-audit, version %s\n", version)
		return 0
	case "--help", "-help", "-h":
		fmt.Fprint(stdout, usage)
		return 0
	case "scan":
		return scan(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "%s\nError: No such command '%s'.\n", usage, args[0])
		return 2
	}
}

func scan(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("scan", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprint(stderr, scanUsage) }
	var outputJSON bool
	fs.BoolVar(&outputJSON, "json", false, "Output results as JSON for CI/CD integration.")
	fs.BoolVar(&outputJSON, "json-output", false, "Output results as JSON for CI/CD integration.")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "Error: unexpected argument %q\n", fs.Arg(0))
		return 2
	}

	results := make([]checks.Result, 0, len(checks.All))
	for _, c := range checks.All {
		results = append(results, runCheck(c))
	}

	if outputJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		if err := enc.Encode(results); err != nil {
			fmt.Fprintln(stderr, "Error:", err)
			return 2
		}
	} else {
		for _, r := range results {
			icon, ok := statusIcons[r.Status]
			if !ok {
				icon = "?"
			}
			fmt.Fprintf(stdout, "%s %s\n", icon, r.Message)
		}
	}

	for _, r := range results {
		if r.Status == checks.Fail {
			return 1
		}
	}
	return 0
}

// runCheck runs one check, turning a panic into a warning result so that
// one broken check cannot stop the scan.
func runCheck(c checks.Check) (r checks.Result) {
	defer func() {
		if p := recover(); p != nil {
			slog.Error("Check failed", "check", c.Name, "error", p)
			r = checks.Result{Name: c.Name, Status: checks.Warn, Message: fmt.Sprintf("Check error: %v", p)}
		}
	}()
	return c.Run()
}
