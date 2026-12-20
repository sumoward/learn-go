# Learning Notes

Ten short lessons for JavaScript, Java, Python, and Ruby developers.
Try the exercises on a scratch branch.

1. **Packages are the unit of reuse.** `cmd/swarmhealth` contains
   `package main`, the executable. `internal/health` is importable from
   this project but not from unrelated modules. Compare the two package
   names printed by `go list ./...`; then locate the one that owns flags.
2. **Structs give data a shape.** Instead of adding keys to a JavaScript
   object or Ruby hash at runtime, declare fields in `Target`. The
   `json:"address"` tag maps a Go name to a JSON key. Change that key in a
   copy of the config; find why a typo is rejected.
3. **Errors are returned, not thrown.** `ParseConfig` returns
   `(Config, error)`. Follow a malformed config from `dec.Decode` through
   the `%w` wrapping and back to `main`. What does the CLI do with a
   non-nil error before it can start any probes?
4. **Interfaces are satisfied implicitly.** Java typically spells out
   `implements`; in Go a value with the right `Write` method satisfies
   `io.Writer`. Compare the two writers passed to `runOnce` in its tests
   with the real `os.Stdout`. The output code doesn't know which it received.
5. **Useful zero values cut setup.** Find `Checker{}` and the
   zero-valued `net.Dialer`. Set `Checker.SlowAfter` in an HTTP test and
   explain what changed versus leaving the duration at zero.
6. **Use `defer` for cleanup.** Like a Python context manager or Java
   try-with-resources, `defer resp.Body.Close()` makes the cleanup easy
   to find; it runs when the surrounding Go function returns. Trace
   where `checkHTTP` registers it and why it can't register it before
   checking the request error.
7. **A context carries cancellation and deadlines.** Think of a
   JavaScript `AbortSignal` passed through the call stack. Trace
   `r.Context()` into `CheckAll` and on to the HTTP request, TCP dial,
   and command. Compare the tests for a server that never sends headers
   with one that flushes headers and never finishes its body.
8. **Start work in goroutines; gather it with channels.** `CheckAll`
   fans out like `Promise.all`, but goroutines can run on multiple
   threads. The channel holds one result per target; the wait group
   proves all sends finished before `close`. On your scratch branch,
   remove the buffer and give `go test -run TestCheckAll -timeout 5s
   ./internal/health` a try. Why can't the receivers reach their loop?
9. **The standard library handles both sides of HTTP.** The `ServeMux`
   pattern `GET /{$}` matches the root path only. Use the handler tests
   to add a 404 case for an unknown path and note that the mux, not
   your business logic, decides the response.
10. **Tests are Go code, and the race detector checks running paths.**
    Find the case slice in `TestCheckHTTP` and add an HTTP 404 case.
    Run `go test -race ./...`; it checks concurrent paths that execute
    in the suite, not every possible production schedule.
