# Setup and Build

Install a supported release from [go.dev](https://go.dev/dl/) (the module
requires Go 1.23 or newer). Run these commands from the repository root.
The app uses only the standard library, so there are no project
dependencies to install.

```sh
go build -o swarmhealth ./cmd/swarmhealth
./swarmhealth -once
./swarmhealth -config config.example.json -addr 127.0.0.1:9090
```

While the server is running, open http://127.0.0.1:9090/ or use
`curl http://127.0.0.1:9090/api/status`. Ctrl-C stops the server.
The example config expects Ollama, access to the Kimi API, and tmux.
Missing targets will be reported as unhealthy; that's not a build error.
For an entirely local smoke test on Unix, save this as a separate
file and pass it with `-config`:

```json
{"targets":[{"name":"local-command","kind":"command","address":"true"}]}
```

The built binary preserves the one-shot exit codes (0 up, 1 degraded,
2 down); `go run` does not relay nonzero exit codes unchanged. For the
full CI check on Linux, with a C compiler for the race detector:

```sh
test -z "$(gofmt -l .)"
go vet ./...
go build ./...
go test -race -count=1 ./...
```
