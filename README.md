# infra-audit

![](infra-audit.png)

A single-command security and health check for Linux and macOS servers. No agents, no dashboards, no config files. Run it, read twelve lines, fix what's red.

## The Problem

Servers drift. The box you hardened on day one slowly stops matching the box you have today:

- Someone enables SSH password auth "just for a minute" and never turns it off.
- A firewall gets disabled during debugging and stays disabled.
- Packages fall months behind on security patches.
- A `.env` full of credentials ends up under `/var/www`.
- Disk creeps toward full, a systemd unit fails, zombies accumulate.

None of these are hard to detect. The problem is that nobody looks until something breaks. Full-blown compliance scanners (Lynis, OpenSCAP, commercial agents) catch all of this, but they take real effort to deploy, produce hundreds of findings, and are overkill for a handful of boxes or a homelab.

`infra-audit` sits in the gap: a dependency-light Python CLI you can install in a minute, run by hand or from cron, and read in ten seconds. It checks the dozen things that actually bite small teams, prints pass/warn/fail for each, and can email you the result on a schedule.

## What It Checks

| Area | Check | Fail condition |
|---|---|---|
| SSH | `PermitRootLogin` | Set to anything other than `no` / `prohibit-password` |
| SSH | `PasswordAuthentication` | Set to `yes` (warns if unset) |
| Network | Firewall status | ufw inactive, or macOS firewall disabled |
| Network | Listening TCP ports | Warns with a count so you can eyeball it |
| System | Root disk usage | ≥ 90% (warns at 80%) |
| System | Memory usage | ≥ 95% (warns at 85%) |
| System | Zombie processes | Warns if any exist |
| System | Failed systemd services | Any unit in `failed` state |
| Docker | Socket permissions | Warns if `/var/run/docker.sock` is world-accessible |
| Docker | `daemon.json` hardening | Warns on `icc`, `userland-proxy`, missing `no-new-privileges` |
| Secrets | Exposed `.env` files | Warns if found under `/var/www`, `/srv`, `/opt` |
| Packages | Outdated packages | Warns on pending updates (apt / dnf / yum / Homebrew) |

Checks that don't apply to the host (no Docker, no systemd, no sshd) pass or warn with a clear message rather than erroring out.

## Example Output

```
$ sudo infra_audit scan
✔️ SSH root login disabled
✔️ SSH password authentication disabled
✔️ Firewall active (ufw)
⚠️ 5 listening TCP port(s) detected
✔️ Disk usage normal: 35%
✔️ Memory usage normal: 54%
✔️ No zombie processes
✔️ No failed services
✔️ Docker socket permissions OK
✔️ No Docker daemon.json found
✔️ No .env files found in common web directories
⚠️ 3 package(s) outdated (apt)
```

Exit code is `1` if any check fails, `0` otherwise. Warnings do not affect the exit code.

## Requirements

- Python 3.11+
- Linux (Debian/Ubuntu, RHEL/Fedora/Rocky/Alma, Amazon Linux) or macOS
- `sudo` for full results. Several checks (sshd config, ufw, Docker socket) need root to read their inputs. Running unprivileged works but will downgrade those to warnings.

## Installation

```bash
git clone https://github.com/tdiprima/infra-audit.git
cd infra-audit
python3 -m venv .venv
source .venv/bin/activate
pip install -e .
```

Or with [uv](https://docs.astral.sh/uv/):

```bash
git clone https://github.com/tdiprima/infra-audit.git
cd infra-audit
uv sync
```

Verify:

```bash
infra_audit --version
```

## Usage

### Run a scan

```bash
sudo infra_audit scan
```

If `infra_audit` is not on root's `PATH`, call the venv binary directly:

```bash
sudo .venv/bin/infra_audit scan
```

### JSON output

For CI pipelines, log shippers, or scripting:

```bash
sudo infra_audit scan --json
```

Each result is an object with `name`, `status` (`pass` / `warn` / `fail`), and `message`:

```json
[
  {
    "name": "ssh_root_login",
    "status": "pass",
    "message": "SSH root login disabled"
  },
  {
    "name": "outdated_packages",
    "status": "warn",
    "message": "3 package(s) outdated (apt)"
  }
]
```

Show only problems:

```bash
sudo infra_audit scan --json | jq '.[] | select(.status != "pass")'
```

Fail a CI job on any hard failure (the exit code already does this):

```bash
sudo infra_audit scan --json > audit.json || echo "audit failed"
```

### Using run.sh

`run.sh` wraps the scan for cron and logging. It locates the venv next to itself, invokes the CLI with `sudo -E` so your `INFRA_AUDIT_*` variables survive, timestamps the run, and optionally tees everything to a log file.

```bash
./run.sh
INFRA_AUDIT_LOG_FILE=/var/log/infra-audit.log ./run.sh
```

## Email Reports

Set `INFRA_AUDIT_EMAIL_TO` and every scan will also email a plain-text report. All configuration comes from environment variables so nothing sensitive is written to disk by the tool.

| Variable | Required | Default | Description |
|---|---|---|---|
| `INFRA_AUDIT_EMAIL_TO` | Yes | | Recipient(s), comma-separated |
| `INFRA_AUDIT_EMAIL_FROM` | No | `infra-audit@<hostname>` | Sender address |
| `INFRA_AUDIT_SMTP_HOST` | No | `localhost` | SMTP server |
| `INFRA_AUDIT_SMTP_PORT` | No | `25` | SMTP port |
| `INFRA_AUDIT_SMTP_USER` | No | | SMTP username |
| `INFRA_AUDIT_SMTP_PASSWORD` | No | | SMTP password |
| `INFRA_AUDIT_SMTP_TLS` | No | `false` | Enable STARTTLS (`true` / `false`) |

The subject line summarizes the result, e.g. `[infra-audit] web01 — 0 FAIL, 2 WARN`, so you can triage from the inbox without opening the message.

Example using Gmail with an [App Password](https://myaccount.google.com/apppasswords):

```bash
export INFRA_AUDIT_EMAIL_TO=you@example.com
export INFRA_AUDIT_SMTP_HOST=smtp.gmail.com
export INFRA_AUDIT_SMTP_PORT=587
export INFRA_AUDIT_SMTP_TLS=true
export INFRA_AUDIT_SMTP_USER=you@gmail.com
export INFRA_AUDIT_SMTP_PASSWORD=your-app-password
sudo -E infra_audit scan
```

Note the `-E`: without it `sudo` drops your environment and no email is sent. Email failures are logged but never change the scan's exit code.

## Scheduled Reports (cron)

The goal is a monthly (or weekly) email you can skim without logging in anywhere.

**1. Put secrets in a root-only env file**

```bash
sudo nano /etc/infra-audit.env      # paste the INFRA_AUDIT_* exports above, without "export"
sudo chmod 600 /etc/infra-audit.env
```

**2. Allow the cron user to run the venv Python without a password** (`sudo visudo`)

```
your-user ALL=(ALL) NOPASSWD: /path/to/infra-audit/.venv/bin/python
```

Skip this step if the cron job runs as root.

**3. Add the cron entry** (`sudo crontab -e` or a file in `/etc/cron.d/`)

```cron
# 06:00 on the 1st of every month
0 6 1 * *  root  set -a && . /etc/infra-audit.env && set +a && /path/to/infra-audit/run.sh
```

`set -a` exports every variable the env file defines so they reach `run.sh` and, via `sudo -E`, the Python process.

**4. Test it the way cron will run it**

```bash
sudo env -i $(cat /etc/infra-audit.env | xargs) /path/to/infra-audit/run.sh
```

If you get an email, you're done.

## Logging

| Variable | Default | Description |
|---|---|---|
| `INFRA_AUDIT_LOG_FILE` | unset | `run.sh` appends all output here in addition to stdout |
| `INFRA_AUDIT_LOG_LEVEL` | `WARNING` | Python log level: `DEBUG`, `INFO`, `WARNING`, `ERROR` |

`INFO` level adds useful detail such as the names of outdated packages and confirmation that an email was sent.

```bash
export INFRA_AUDIT_LOG_FILE=/var/log/infra-audit.log
export INFRA_AUDIT_LOG_LEVEL=INFO
```

## Project Layout

```
infra_audit/
├── cli.py            # click entry point, output formatting, exit codes
├── notifier.py       # SMTP email report
├── utils.py          # run_command(), make_result(), status constants
└── checks/
    ├── __init__.py   # ALL_CHECKS list (order = output order)
    ├── ssh.py
    ├── firewall.py
    ├── system.py
    ├── docker.py
    ├── devsecops.py
    └── packages.py
run.sh                # cron-safe wrapper
```

### Adding a check

A check is a zero-argument function that returns `make_result(name, status, message)`. Drop it in the relevant module and append it to `ALL_CHECKS` in `infra_audit/checks/__init__.py`. Exceptions are caught by the CLI and reported as warnings, so a broken check never aborts the scan.

## Limitations

- Host-local only. It audits the machine it runs on; there is no remote or fleet mode.
- Point-in-time. It reports current state and does not track history or diff against previous runs.
- Opinionated but shallow. It is a smoke test, not a compliance framework. Use Lynis or OpenSCAP when you need CIS benchmark coverage.
- The open-ports check reports a count only; it does not know which ports you intended to expose.

## License

MIT. See [LICENSE](LICENSE).

<br>
