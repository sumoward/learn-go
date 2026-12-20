// Command swarmhealth is the learn-go sample app: a tiny health-check
// service for a local AI-agent swarm (Ollama, a cloud API, tmux).
//
//	go run ./cmd/swarmhealth              # serve http://127.0.0.1:8080
//	go build ./cmd/swarmhealth && ./swarmhealth -once
//	go run ./cmd/swarmhealth -config targets.json -addr 127.0.0.1:9090
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"text/tabwriter"
	"time"
	"unicode"

	"github.com/sumoward/learn-go/internal/health"
)

func main() {
	var (
		addr       = flag.String("addr", "127.0.0.1:8080", "listen address for the status page")
		configPath = flag.String("config", "", "JSON config file (default: built-in swarm targets)")
		once       = flag.Bool("once", false, "run checks once, print a table, exit 0/1/2")
		timeout    = flag.Duration("timeout", 5*time.Second, "deadline for one round of checks")
	)
	flag.Parse()
	if *timeout <= 0 {
		fatal(fmt.Errorf("-timeout must be positive"))
	}

	targets := health.DefaultTargets()
	if *configPath != "" {
		f, err := os.Open(*configPath)
		if err != nil {
			fatal(err)
		}
		cfg, err := health.ParseConfig(f)
		_ = f.Close()
		if err != nil {
			fatal(err)
		}
		targets = cfg.Targets
	}

	if *once {
		code, err := runOnce(os.Stdout, targets, *timeout)
		if err != nil {
			fatal(err)
		}
		os.Exit(code)
	}

	srv := health.Server{Targets: targets, Timeout: *timeout}
	server := &http.Server{
		Addr:              *addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second, // slow-loris guard, one field
	}
	listener, err := net.Listen("tcp", server.Addr)
	if err != nil {
		fatal(err)
	}
	fmt.Printf("swarmhealth: %d targets, listening on %s (Ctrl-C to stop)\n",
		len(targets), listener.Addr())
	if err := server.Serve(listener); err != nil {
		fatal(err)
	}
}

func runOnce(out io.Writer, targets []health.Target, timeout time.Duration) (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	results := health.Checker{}.CheckAll(ctx, targets)

	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintln(w, "TARGET\tSTATUS\tLATENCY\tDETAIL"); err != nil {
		return 1, err
	}
	for _, r := range results {
		if _, err := fmt.Fprintf(w, "%s\t%s\t%d ms\t%s\n",
			terminalText(r.Name), r.Status, r.LatencyMS(), terminalText(r.Detail)); err != nil {
			return 1, err
		}
	}
	if err := w.Flush(); err != nil {
		return 1, err
	}

	summary := health.Summarize(results)
	if _, err := fmt.Fprintf(out, "\n%d up, %d degraded, %d down\n", summary.Up, summary.Degraded, summary.Down); err != nil {
		return 1, err
	}
	return summary.ExitCode(), nil
}

func terminalText(s string) string {
	return strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) {
			return unicode.ReplacementChar
		}
		return r
	}, s)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "swarmhealth:", terminalText(err.Error()))
	os.Exit(1)
}
