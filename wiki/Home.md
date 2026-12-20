# Learn Go

My learning and showcase space for Go. Day 2 of the one-learn-repo-a-day
series (Day 1: learn-rust, a ghost-bus log analyser).

## Sample app: swarmhealth

A Pi swarm health-check service: it polls Ollama (`/api/tags`), the Kimi
API and the tmux server holding the agent panes concurrently under one
context deadline, and reports up / degraded / down on a
status page (`GET /`), as JSON (`GET /api/status`), or as a one-shot
terminal table with a scriptable exit code (`-once`, 0/1/2).

Standard library only. That is the headline lesson: goroutines, channels,
`context`, `net/http` (client *and* server), `html/template`,
`encoding/json` and `os/exec` cover the whole job, and `go build` produces
one executable with no separate Go runtime to install.

## Pages

- [Setup and Build](Setup-and-Build.md) — build and run the sample
- [Topics and Structure](Topics-and-Structure.md) — map the packages and probes
- [Learning Notes](Learning-Notes.md) — ten Go lessons and exercises
- [AI Lessons Learned](AI-Lessons-Learned.md) — what the AI got wrong, what Go taught
- [Ideas](Ideas.md) — extension ideas found while building
- [Build Log](Build-Log.md) — how Day 2 went

## Run

```sh
go run ./cmd/swarmhealth          # http://127.0.0.1:8080
go build ./cmd/swarmhealth
./swarmhealth -once               # table + exit code
go test -race ./...
```
