# Build Log

## 2026-12-18 — Day 2: learn-go

- Verified live repo first: scaffold-only at head `a8bf75a` (README,
  LICENSE, CONTRIBUTING, SECURITY, CODE_OF_CONDUCT, templates, wiki seeds;
  no code, no ACCESSIBILITY.md yet). Nothing duplicated.
- Build machine had no Go toolchain; installed the official go1.27.5
  tarball locally (module targets Go 1.23 for compatibility).
- Built **swarmhealth**: concurrent health checks (HTTP/TCP/command) for
  Ollama, the Kimi API and tmux, with context deadlines, an up/degraded/
  down model, a status page, a JSON API, `/healthz`, and a `-once` mode
  with exit codes 0/1/2. Standard library only — `go.mod` has no requires.
- Tests: 8 test functions, table-driven with parallel subtests (HTTP
  states, context cutoff, command, TCP, concurrency timing + sort order,
  config validation, exit codes, handlers) — all pass, `go vet` clean,
  `go test -race` clean.
- Live demo captured for the README: fake Ollama up in 6ms, Kimi degraded
  (401, no key), tmux degraded (no server) — exit code 1.
- Community standards completed: README rewritten, ACCESSIBILITY.md
  added; existing LICENSE/CONTRIBUTING/SECURITY/CODE_OF_CONDUCT/templates
  left untouched. CI staged at `docs/github-actions-ci.yml` (the pushing
  automation cannot write workflow files — same limit as Day 1).
- Wiki pages (Home, Ideas, AI-Lessons-Learned, Build-Log) updated in
  `wiki/`; publishing them to the GitHub wiki UI, About description/topics
  and any master→main rename are not exposed by the connector and remain
  pending a browser session.
- Next: Day 3, learn-typescript — Omarchy plugin data validator.

## Review

- Moved CI into `.github/workflows/` with format, vet, build, and race
  checks on Ubuntu.
- Tightened local defaults and probe boundaries, added regression tests,
  and expanded the wiki into a guided Go walkthrough.
