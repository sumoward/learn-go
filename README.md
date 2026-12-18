# Learn Go — Pi swarm health-check service

I use this repository as my learning and showcase space for Go. The sample
app is **swarmhealth**: a tiny health-check service for my local AI-agent
swarm — it polls Ollama, the Kimi API and the tmux server holding the agent
panes, concurrently, with per-check timeouts, and serves a status page plus
a JSON API. Standard library only: no third-party dependencies at all.

This is Day 2 of my one-learn-repo-a-day series (Day 1 was
[learn-rust](https://github.com/sumoward/learn-rust)).

## Why Go for this

Health-checking is Go's home turf: goroutines make "check everything at
once, each with its own deadline" a few lines, `net/http` covers both the
probing client and the status-page server, and the result is a single
static binary I can drop on the Legion laptop or the Omarchy box with no
runtime to install.

## Run it

Requires Go 1.23+.

```sh
# Status page + JSON API on http://localhost:8080
go run ./cmd/swarmhealth

# One round of checks, print a table, exit 0 (all up) / 1 (degraded) / 2 (down)
go run ./cmd/swarmhealth -once

# Your own targets, different port and deadline
go run ./cmd/swarmhealth -config config.example.json -addr :9090 -timeout 3s

# Single binary
go build -o swarmhealth ./cmd/swarmhealth
```

Endpoints:

- `GET /` — human status page (refresh to re-check)
- `GET /api/status` — the same results as JSON
- `GET /healthz` — liveness of swarmhealth itself (does not check targets)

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

With no `-config`, the first three are the built-in defaults. Unknown JSON
keys are rejected, so a typo fails loudly instead of silently checking
nothing.

## Tests

```sh
go test ./...          # table-driven tests, httptest servers, no network
go test ./... -race    # race detector clean
go vet ./...
```

The tests cover HTTP up/degraded/down/rate-limited/slow, context-deadline
cutoff of a hung endpoint, TCP and command probes, config validation,
exit-code mapping, the HTTP handlers, and a timing test proving the checks
really do run concurrently (3×300 ms targets finish in ~300 ms, not 900).

CI is staged at [`docs/github-actions-ci.yml`](docs/github-actions-ci.yml)
(move it to `.github/workflows/ci.yml` to enable — the automation that
pushed this could not write workflow files).

## Layout

- `cmd/swarmhealth/` — flags, `-once` table, server startup
- `internal/health/` — targets, config, concurrent checker, status server
- `wiki/` — seed pages for the GitHub wiki (Home, Ideas, AI-Lessons-Learned,
  Build-Log)

## Documentation

- Wiki: https://github.com/sumoward/learn-go/wiki
- AI lessons learned: https://github.com/sumoward/learn-go/wiki/AI-Lessons-Learned

Seed pages for the wiki are kept in [`wiki/`](wiki/) in this repository
until they are published to the GitHub wiki.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Participation is covered by
[CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md). For security issues, see
[SECURITY.md](SECURITY.md). Accessibility commitments are in
[ACCESSIBILITY.md](ACCESSIBILITY.md).

## Licence

MIT — see [LICENSE](LICENSE).
