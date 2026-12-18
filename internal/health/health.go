// Package health checks whether the pieces of a local AI-agent swarm
// (Ollama, a cloud API, a tmux session, ...) are actually up.
//
// It is the core of the learn-go sample app: a Pi swarm health-check
// service. Everything here is standard library only, which is rather
// the point of Go — net/http, context, goroutines and channels cover
// the whole job without a single third-party dependency.
package health

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os/exec"
	"sort"
	"strings"
	"sync"
	"time"
)

// Kind is how a target is probed.
type Kind string

const (
	KindHTTP    Kind = "http"    // GET a URL, expect a 2xx/3xx status
	KindTCP     Kind = "tcp"     // dial host:port
	KindCommand Kind = "command" // run a command, expect exit code 0
)

// Target is one thing worth checking: an Ollama server, the Kimi API,
// a tmux session holding the swarm panes, and so on.
type Target struct {
	Name string `json:"name"`
	Kind Kind   `json:"kind"`
	// URL for KindHTTP, host:port for KindTCP, shell words for
	// KindCommand (split on whitespace; no shell quoting — deliberate,
	// see the wiki lessons page).
	Address string `json:"address"`
}

// Validate reports whether the target is well formed.
func (t Target) Validate() error {
	if strings.TrimSpace(t.Name) == "" {
		return fmt.Errorf("target with address %q has no name", t.Address)
	}
	if strings.TrimSpace(t.Address) == "" {
		return fmt.Errorf("target %q has no address", t.Name)
	}
	switch t.Kind {
	case KindHTTP, KindTCP, KindCommand:
		return nil
	default:
		return fmt.Errorf("target %q has unknown kind %q (want http, tcp or command)", t.Name, t.Kind)
	}
}

// Config is the JSON file shape: {"targets": [ ... ]}.
type Config struct {
	Targets []Target `json:"targets"`
}

// ParseConfig decodes and validates a config document.
func ParseConfig(r io.Reader) (Config, error) {
	var cfg Config
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields() // a typo'd key should fail loudly, not silently
	if err := dec.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("parsing config: %w", err)
	}
	if len(cfg.Targets) == 0 {
		return Config{}, fmt.Errorf("config has no targets")
	}
	seen := make(map[string]bool, len(cfg.Targets))
	for _, t := range cfg.Targets {
		if err := t.Validate(); err != nil {
			return Config{}, err
		}
		if seen[t.Name] {
			return Config{}, fmt.Errorf("duplicate target name %q", t.Name)
		}
		seen[t.Name] = true
	}
	return cfg, nil
}

// Status is the outcome of one check.
type Status string

const (
	StatusUp       Status = "up"
	StatusDegraded Status = "degraded" // answered, but not happily (e.g. HTTP 500, slow)
	StatusDown     Status = "down"     // no answer at all
)

// Result is one target's check outcome.
type Result struct {
	Name    string        `json:"name"`
	Kind    Kind          `json:"kind"`
	Address string        `json:"address"`
	Status  Status        `json:"status"`
	Detail  string        `json:"detail"`
	Latency time.Duration `json:"latency_ns"`
}

// LatencyMS is the latency in whole milliseconds, for display.
func (r Result) LatencyMS() int64 { return r.Latency.Milliseconds() }

// Checker probes targets. The zero value is usable; fields exist so
// tests can inject a client and a "slow" threshold.
type Checker struct {
	Client *http.Client
	// SlowAfter marks an otherwise-up HTTP/TCP answer as degraded.
	// Zero means the default of 2 seconds.
	SlowAfter time.Duration
}

func (c Checker) slowAfter() time.Duration {
	if c.SlowAfter > 0 {
		return c.SlowAfter
	}
	return 2 * time.Second
}

func (c Checker) httpClient() *http.Client {
	if c.Client != nil {
		return c.Client
	}
	return http.DefaultClient
}

// Check probes one target. The caller's context carries the deadline;
// every probe kind honours it (HTTP request, TCP dial, command kill).
func (c Checker) Check(ctx context.Context, t Target) Result {
	start := time.Now()
	res := Result{Name: t.Name, Kind: t.Kind, Address: t.Address}

	switch t.Kind {
	case KindHTTP:
		res.Status, res.Detail = c.checkHTTP(ctx, t.Address)
	case KindTCP:
		res.Status, res.Detail = c.checkTCP(ctx, t.Address)
	case KindCommand:
		res.Status, res.Detail = checkCommand(ctx, t.Address)
	default:
		res.Status, res.Detail = StatusDown, fmt.Sprintf("unknown kind %q", t.Kind)
	}

	res.Latency = time.Since(start)
	if res.Status == StatusUp && res.Latency > c.slowAfter() {
		res.Status = StatusDegraded
		res.Detail += fmt.Sprintf(" (slow: %s)", res.Latency.Round(time.Millisecond))
	}
	return res
}

func (c Checker) checkHTTP(ctx context.Context, url string) (Status, string) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return StatusDown, err.Error()
	}
	req.Header.Set("User-Agent", "swarmhealth (learn-go sample)")
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return StatusDown, trimErr(err)
	}
	defer resp.Body.Close()
	// Drain a little so the connection can be reused; the body itself
	// (Ollama's model list, say) is not our business here.
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))

	detail := fmt.Sprintf("HTTP %d %s", resp.StatusCode, http.StatusText(resp.StatusCode))
	switch {
	case resp.StatusCode >= 200 && resp.StatusCode < 400:
		return StatusUp, detail
	case resp.StatusCode == http.StatusTooManyRequests:
		// Rate-limited is not dead — for a cloud API like Kimi this is
		// exactly the "alive but throttling you" signal worth surfacing.
		return StatusDegraded, detail + " (rate limited)"
	default:
		return StatusDegraded, detail
	}
}

func (c Checker) checkTCP(ctx context.Context, address string) (Status, string) {
	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", address)
	if err != nil {
		return StatusDown, trimErr(err)
	}
	_ = conn.Close()
	return StatusUp, "TCP connect ok"
}

func checkCommand(ctx context.Context, command string) (Status, string) {
	words := strings.Fields(command)
	if len(words) == 0 {
		return StatusDown, "empty command"
	}
	// CommandContext kills the process when ctx expires — a hung
	// `tmux ls` cannot wedge the whole status page.
	out, err := exec.CommandContext(ctx, words[0], words[1:]...).CombinedOutput()
	first := firstLine(string(out))
	if err != nil {
		if first != "" {
			return StatusDegraded, fmt.Sprintf("%v: %s", err, first)
		}
		return StatusDegraded, err.Error()
	}
	if first != "" {
		return StatusUp, first
	}
	return StatusUp, "exit 0"
}

// CheckAll probes every target concurrently — one goroutine each —
// and returns results sorted by target name so output is stable.
// Total wall time is roughly the slowest single check, not the sum:
// that, in one function, is why Go suits this job.
func (c Checker) CheckAll(ctx context.Context, targets []Target) []Result {
	results := make(chan Result, len(targets)) // buffered: senders never block
	var wg sync.WaitGroup
	for _, t := range targets {
		wg.Add(1)
		go func(t Target) {
			defer wg.Done()
			results <- c.Check(ctx, t)
		}(t)
	}
	wg.Wait()
	close(results)

	out := make([]Result, 0, len(targets))
	for r := range results {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Summary counts results by status.
type Summary struct {
	Up       int `json:"up"`
	Degraded int `json:"degraded"`
	Down     int `json:"down"`
}

// Summarize tallies a result set.
func Summarize(results []Result) Summary {
	var s Summary
	for _, r := range results {
		switch r.Status {
		case StatusUp:
			s.Up++
		case StatusDegraded:
			s.Degraded++
		case StatusDown:
			s.Down++
		}
	}
	return s
}

// ExitCode maps a summary to a process exit code for -once mode:
// 0 all up, 1 something degraded, 2 something down.
func (s Summary) ExitCode() int {
	switch {
	case s.Down > 0:
		return 2
	case s.Degraded > 0:
		return 1
	default:
		return 0
	}
}

// DefaultTargets is the out-of-the-box swarm: local Ollama, the Kimi
// API, and the tmux server that holds the agent panes.
func DefaultTargets() []Target {
	return []Target{
		{Name: "ollama", Kind: KindHTTP, Address: "http://localhost:11434/api/tags"},
		{Name: "kimi-api", Kind: KindHTTP, Address: "https://api.moonshot.ai/v1/models"},
		{Name: "tmux-swarm", Kind: KindCommand, Address: "tmux ls"},
	}
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if len(s) > 120 {
		s = s[:120] + "…"
	}
	return s
}

// trimErr shortens the very long wrapped errors net/http produces
// (url.Error repeats the whole URL) down to the useful tail.
func trimErr(err error) string {
	msg := err.Error()
	if i := strings.LastIndex(msg, ": "); i >= 0 && len(msg) > 90 {
		return msg[i+2:]
	}
	return msg
}
