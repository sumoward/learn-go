# Ideas

Extension ideas discovered while building swarmhealth:

1. **History + uptime.** Append each round to a JSONL file (or SQLite via
   a pure-Go driver) and show 24h uptime per target — turns a snapshot
   into the "was Kimi flaky last night?" answer.
2. **Watch mode with alerting.** `-watch 30s` re-checks on a ticker and
   only speaks up on state *changes* (up→down), via a desktop
   notification or a WhatsApp/email hook — the difference between a
   dashboard and a monitor.
3. **Authenticated Kimi check.** Read `KIMI_API_KEY` from the environment
   and send the `Authorization` header, so the check distinguishes
   "reachable" from "key works and quota remains" — and never put the key
   in the config file.
4. **Ollama depth.** Parse `/api/tags` and `/api/ps` to report which
   models are loaded and their VRAM footprint, not just that the port
   answers — a loaded 9B model vs an idle server are different states.
5. **tmux pane inventory.** `tmux list-panes -a -F ...` to count agent
   panes per session and flag a swarm that has quietly shrunk.
6. **Prometheus `/metrics`.** Hand-rolled text exposition (still stdlib)
   so the Omarchy box can graph latencies; learn the format by writing it.
7. **Config hot-reload.** Watch the config file with `os.Stat` polling in
   a goroutine and swap targets atomically (`atomic.Pointer`) — a good
   excuse to learn `sync/atomic` properly.
8. **Cross-compile the release.** `GOOS=windows go build` for the Legion
   and a small Makefile/`justfile` — feel how boring Go makes the thing
   that is painful everywhere else.
