# 🛡️ Infrastructure Audit CLI ⚙️

## Problem

Linux and macOS servers often drift from security best practices over time. Misconfigurations go unnoticed, packages fall behind, and small issues compound into real vulnerabilities.

## Solution

`infra-audit` scans a host and reports security and reliability issues in seconds. It checks SSH configuration, firewall status, Docker security, disk and memory health, zombie processes, exposed secrets, and outdated packages.

## Example Output

```
$ ./infra-audit scan
✔ SSH root login disabled
✔ SSH password authentication disabled
✔ Firewall active (ufw)
⚠ 5 listening TCP port(s) detected
✔ Disk usage normal: 35%
✔ Memory usage normal: 54%
✔ No zombie processes
⚠ systemctl not available (non-systemd host)
✔ Docker socket permissions OK
✔ No Docker daemon.json found
✔ No .env files found in common web directories
⚠ 3 package(s) outdated (apt)
```

## Installation

Requires Go 1.22 or newer.

```bash
go install github.com/tdiprima/infra-audit/cmd/infra-audit@latest
```

> **Note:** With `go install`, run it as `infra-audit scan`, without the `./`. The binary goes in `~/go/bin` by default, so that folder must be in your `PATH`:
>
> ```bash
> export PATH="$PATH:$(go env GOPATH)/bin"
> ```

Or build from source:

```bash
git clone https://github.com/tdiprima/infra-audit.git
cd infra-audit
go build -o infra-audit ./cmd/infra-audit
```

The result is a single static binary with no runtime dependencies, so you can copy it to any host. To build for another platform, set `GOOS`/`GOARCH`, e.g. `GOOS=darwin GOARCH=arm64 go build ./cmd/infra-audit`.

## Usage

Run all checks:

```bash
./infra-audit scan
```

Output as JSON for CI/CD pipelines:

```bash
./infra-audit scan --json
```

Pipe into `jq` for filtering:

```bash
./infra-audit scan --json | jq '.[] | select(.status != "pass")'
```

The command exits with status `1` if any check fails, so it can gate a CI job.

Set `INFRA_AUDIT_LOG_LEVEL` (`DEBUG`, `INFO`, `WARNING`, `ERROR`) to see diagnostic logs on stderr.

## Development

```bash
go test ./...
go vet ./...
```

<br>
