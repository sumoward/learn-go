# Learn Go — Pi swarm health-check service

I use this repository as my learning and showcase space for Go. The sample
app is **swarmhealth**: a tiny health-check service for my local AI-agent
swarm — it polls Ollama, the Kimi API and the tmux server holding the agent
panes concurrently under a shared deadline, and serves a status page plus
a JSON API. Standard library only: no third-party dependencies at all.

This is Day 2 of my one-learn-repo-a-day series (Day 1 was
[learn-rust](https://github.com/sumoward/learn-rust)).

## Why Go for this

Health-checking is Go's home turf: goroutines make "check everything at
once, with one deadline" a few lines. `net/http` covers both the probing
client and the status-page server, and the result is a single executable
with no separate Go runtime to install.

## Run it

Requires Go 1.23 or newer. Use a current, supported Go toolchain for regular
use; CI also checks compatibility with the minimum version.

```sh
# Status page + JSON API on http://127.0.0.1:8080
go run ./cmd/swarmhealth

# Your own targets, different port and deadline
go run ./cmd/swarmhealth -config config.example.json -addr 127.0.0.1:9090 -timeout 3s

# Use the built binary for the exact exit code; go run wraps non-zero exits
go build -o swarmhealth ./cmd/swarmhealth
./swarmhealth -once
```

Endpoints:

- `GET /` — human status page (refresh to re-check)
- `GET /api/status` — the same results as JSON
- `GET /healthz` — liveness of swarmhealth itself (does not check targets)

The status endpoints run a fresh check on each request and return HTTP 200
even when a target is down. For scripting, the binary exits 0 when all
targets are up, 1 for a degraded target (or a CLI error), and 2 if any
target is down. `-timeout` must be positive and defaults to 5 seconds;
all probes in a round share that deadline.

## Terminal demo

Real output from the build machine (fake Ollama on :11434, no API key for
Kimi, no tmux server running — so one of each flavour of not-quite-up):

```text
$ swarmhealth -once
TARGET      STATUS    LATENCY  DETAIL
kimi-api    degraded  584 ms   HTTP 401 Unauthorized
ollama      up        6 ms     HTTP 200 OK
tmux-swarm  degraded  9 ms     exit status 1: error connecting to /tmp/tmux-0/default (No such file or directory)

1 up, 2 degraded, 0 down
$ echo $?
1
```

Note the design decision on show: a 401 from Kimi counts as **degraded**,
not down — the API is reachable, it just will not talk to us without a
key. "Answered unhappily" and "did not answer" are different problems and
get different statuses (and exit codes).

## Configuration

Targets are JSON (`config.example.json`); three probe kinds:

```json
{"targets": [
  {"name": "ollama",     "kind": "http",    "address": "http://localhost:11434/api/tags"},
  {"name": "kimi-api",   "kind": "http",    "address": "https://api.moonshot.ai/v1/models"},
  {"name": "tmux-swarm", "kind": "command", "address": "tmux ls"},
  {"name": "ollama-tcp", "kind": "tcp",     "address": "127.0.0.1:11434"}
]}
```

With no `-config`, the first three are the built-in defaults. The file must
contain exactly one JSON object with at least one target. Unknown fields
and duplicate target names are rejected.

- **HTTP:** an absolute HTTP(S) URL without embedded credentials. If a
  numeric port is specified, it must be in the range 1–65535. The
  probe uses GET, follows redirects per `http.Client`, and checks the
  final status without reading the response body. A 2xx/3xx is healthy,
  other HTTP responses are degraded, and request failures are down.
- **TCP:** `host:port` (bracket IPv6 hosts, or use `:port` for the
  local system). Use a port from 1–65535 or a known TCP service name
  (for example, `http`). The probe checks that a connection opens,
  not that an application protocol works.
- **Command:** an executable followed by whitespace-separated arguments;
  Go does not interpret quotes, pipes or glob patterns. Exit zero is
  healthy, command errors (including a missing binary) are degraded,
  and a canceled or timed-out command check is down. Diagnostics capture
  at most 4 KiB of combined output and show at most the first 120 characters
  of the first line (plus a truncation marker). Cancellation kills the
  direct process, not an entire process tree; only use short-lived probes.

Any otherwise healthy probe taking more than two seconds is degraded.

### Trust boundary

Only load config files you control: command targets execute with your
permissions, and network targets can reach services accessible to your
machine. The server defaults to IPv4 loopback. It has no authentication
and publishes target addresses and diagnostic output on both status
endpoints, so don't expose it to untrusted clients or put secrets in URLs,
command arguments, or command output.

## Tests

```sh
test -z "$(gofmt -l .)"
go vet ./...
go build ./...
go test -race -count=1 ./...
```

These are the checks in [CI](.github/workflows/ci.yml), on Ubuntu with
the minimum and current stable Go versions. Tests use loopback listeners
and local Unix commands, not Ollama, Kimi or tmux.

## Layout

- `cmd/swarmhealth/` — flags, `-once` table, server startup
- `internal/health/` — targets, config, concurrent checker, status server
- `wiki/` — Go walkthrough, setup, project map, and notes from building with AI

## Documentation

Start with [Learning Notes](wiki/Learning-Notes.md), ten short exercises
for developers coming from JavaScript, Java, Python or Ruby. See also
[Setup and Build](wiki/Setup-and-Build.md), [Topics and Structure](wiki/Topics-and-Structure.md)
and [AI Lessons Learned](wiki/AI-Lessons-Learned.md).

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Participation is covered by
[CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md). For security issues, see
[SECURITY.md](SECURITY.md). Accessibility commitments are in
[ACCESSIBILITY.md](ACCESSIBILITY.md).

## Licence

MIT — see [LICENSE](LICENSE).
