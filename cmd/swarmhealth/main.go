// Command swarmhealth is the learn-go sample app: a tiny health-check
// service for a local AI-agent swarm (Ollama, a cloud API, tmux).
//
//	go run ./cmd/swarmhealth              # serve http://localhost:8080
//	go run ./cmd/swarmhealth -once        # check once, print, exit 0/1/2
//	go run ./cmd/swarmhealth -config targets.json -addr :9090
package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"text/tabwriter"
	"time"

	"github.com/sumoward/learn-go/internal/health"
)

func main() {
	var (
		addr       = flag.String("addr", ":8080", "listen address for the status page")
		configPath = flag.String("config", "", "JSON config file (default: built-in swarm targets)")
		once       = flag.Bool("once", false, "run checks once, print a table, exit 0/1/2")
		timeout    = flag.Duration("timeout", 5*time.Second, "deadline for one round of checks")
	)
	flag.Parse()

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
		os.Exit(runOnce(targets, *timeout))
	}

	srv := health.Server{Targets: targets, Timeout: *timeout}
	fmt.Printf("swarmhealth: %d targets, status page on http://localhost%s (Ctrl-C to stop)\n",
		len(targets), *addr)
	server := &http.Server{
		Addr:              *addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second, // slow-loris guard, one field
	}
	if err := server.ListenAndServe(); err != nil {
		fatal(err)
	}
}

func runOnce(targets []health.Target, timeout time.Duration) int {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	results := health.Checker{}.CheckAll(ctx, targets)

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "TARGET\tSTATUS\tLATENCY\tDETAIL")
	for _, r := range results {
		fmt.Fprintf(w, "%s\t%s\t%d ms\t%s\n", r.Name, r.Status, r.LatencyMS(), r.Detail)
	}
	_ = w.Flush()

	summary := health.Summarize(results)
	fmt.Printf("\n%d up, %d degraded, %d down\n", summary.Up, summary.Degraded, summary.Down)
	return summary.ExitCode()
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "swarmhealth:", err)
	os.Exit(1)
}
