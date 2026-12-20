# AI Lessons Learned

What the AI got wrong, and what Go taught:

1. **No toolchain installed (again).** Day 1 had no cargo; Day 2 had no
   `go`. Lesson carried over and applied: verify the toolchain before
   writing code. Go's official tarball unpacked in seconds, and the first
   `go test` run spent ~70s compiling the standard library — after that,
   the whole suite runs in ~0.3s. Never ship Go that has not been compiled.
2. **A 401 is not "down".** The first live run reported the Kimi API as
   `degraded — HTTP 401 Unauthorized` (no key sent) while Ollama was
   `down — connection refused`. That three-state model (up / degraded /
   down) turned out to be the most valuable design decision in the app:
   "answered unhappily" (401, 429 rate-limit, 500, slow) and "did not
   answer" are different operational problems, and collapsing them into a
   boolean throws away exactly the signal a swarm operator needs.
3. **`context.Context` is the timeout story, end to end.** One deadline
   bounds the HTTP request (`NewRequestWithContext`), the TCP dial
   (`Dialer.DialContext`) and the external command
   (`exec.CommandContext`, which kills the direct process). The test with a
   10-second hanging endpoint returns in ~150ms because of it. In most
   languages each of those is a different timeout API; in Go it is one
   value threaded through.
4. **Concurrency you can test.** `CheckAll` is a goroutine per target, a
   buffered channel and a `WaitGroup` — about fifteen lines. The timing
   test (3×300ms endpoints finishing in ~300ms, not 900ms) and
   `go test -race` make the concurrency claim verifiable rather than
   aspirational. Note the buffered channel: senders never block, so the
   collector can `wg.Wait()` before draining without deadlocking.
5. **The loop-variable trap is mostly history.** Passing `t` explicitly
   into the goroutine closure is still the clear, safe style, but since
   Go 1.22 loop variables are per-iteration — the classic "all goroutines
   see the last target" bug no longer bites. Knowing which version changed
   the semantics matters when reading older Go advice.
6. **Stdlib ate the router.** Go 1.22's `http.ServeMux` understands method
   patterns (`GET /api/status`, `GET /{$}`) and returns 405 itself, so
   the chi/gorilla dependency a 2019 tutorial would reach for is simply
   unnecessary. Check what the current stdlib does before adding a module.
7. **Errors are values, and they are verbose.** `net/http` wraps failures
   in `*url.Error` repeating the whole URL; the detail column needed a
   small `trimErr` helper. And `json.Decoder.DisallowUnknownFields` turned
   a config typo (`adress`) into a loud error instead of a silently
   unchecked target — strictness is opt-in, so opt in.
8. **Command checks split on whitespace — deliberately.** `tmux ls` is
   split with `strings.Fields` and run without a shell: no quoting or
   pipes are interpreted by swarmhealth. That isn't a sandbox: the
   config chooses what runs with your permissions.
9. **`html/template` vs `text/template` is a security choice.** The status
   page interpolates target names and addresses from a config file;
   `html/template`'s contextual auto-escaping means a hostile name cannot
   inject markup. Same API, very different safety — pick the right one.
10. **The binary is 14 MB and that is fine.** A standard-library-only
    binary with the runtime inside, cross-compilable with two environment
    variables. For a tool that must run on the Legion (Windows), in WSL
    and on Omarchy, deployment boringness beats size.

## Lessons from the review

- **Prove the behavior at the boundary.** The original hung-endpoint
  test covered waiting for headers. A second test flushes headers but
  leaves the body open: it checks that a status-only probe doesn't wait
  for a body it won't use.
- **Read what the timeout API actually promises.** `CommandContext`
  kills the direct process, but an inherited output pipe can still hold
  up `Wait`. A regression test exercises that case; `WaitDelay` bounds
  the wait, and a capped writer bounds captured output independently.
- **A workflow file is not a CI run.** The original YAML lived under
  `docs/`. Put it under `.github/workflows/` and verify that GitHub
  actually runs it on the PR.
