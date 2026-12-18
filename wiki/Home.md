# Learn Go

My learning and showcase space for Go. Day 2 of the one-learn-repo-a-day
series (Day 1: learn-rust, a ghost-bus log analyser).

## Sample app: swarmhealth

A Pi swarm health-check service: it polls Ollama (`/api/tags`), the Kimi
API and the tmux server holding the agent panes — concurrently, each check
bounded by a context deadline — and reports up / degraded / down on a
status page (`GET /`), as JSON (`GET /api/status`), or as a one-shot
terminal table with a scriptable exit code (`-once`, 0/1/2).

Standard library only. That is the headline lesson: goroutines, channels,
`context`, `net/http` (client *and* server), `html/template`,
`encoding/json` and `os/exec` cover the whole job, and `go build` produces
one static binary for the Legion/Omarchy box.

## Pages

- [Ideas](Ideas) — extension ideas found while building
- [AI-Lessons-Learned](AI-Lessons-Learned) — what the AI got wrong, what Go taught
- [Build-Log](Build-Log) — how Day 2 went

## Run

```sh
go run ./cmd/swarmhealth          # http://localhost:8080
go run ./cmd/swarmhealth -once    # table + exit code
go test ./... -race
```
