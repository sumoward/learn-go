# Topics and Structure

| Where | Start reading at | What it shows |
| --- | --- | --- |
| `cmd/swarmhealth/main.go` | `main`, `runOnce` | Flags, binary exit codes, listeners, and writing a terminal table |
| `internal/health/health.go` | `ParseConfig`, `Checker.Check`, `Checker.CheckAll` | Struct tags, errors, contexts, external processes, channels, and a wait group |
| `internal/health/server.go` | `Server.Handler`, `runChecks` | Method-aware routes, request-scoped cancellation, JSON and HTML rendering |
| `internal/health/health_test.go` | `TestCheckHTTP`, `TestServerHandlers` | Parallel table tests, local test servers, and handler assertions |
| `cmd/swarmhealth/main_test.go` | `TestRunOnceReturnsWriteError` | Testing an I/O boundary by supplying an `io.Writer` |

Follow one `GET /api/status` request: the mux selects `handleAPIStatus`,
`runChecks` derives a context with a deadline, `CheckAll` fans out to the
targets, and the handler encodes the sorted results. The HTML path
uses the same report. `GET /healthz` deliberately skips the probes.
The CLI takes a different path to the same checker and summary.
