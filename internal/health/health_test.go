package health

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// statusServer returns a test server that always replies with code,
// after an optional delay.
func statusServer(t *testing.T, code int, delay time.Duration) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if delay > 0 {
			select {
			case <-time.After(delay):
			case <-r.Context().Done():
				return
			}
		}
		w.WriteHeader(code)
		fmt.Fprintln(w, `{"models":[]}`)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestCheckHTTP is the classic Go table test: cases as data, subtests
// via t.Run, t.Parallel so the slow cases overlap instead of stacking.
func TestCheckHTTP(t *testing.T) {
	t.Parallel()
	up := statusServer(t, http.StatusOK, 0)
	limited := statusServer(t, http.StatusTooManyRequests, 0)
	broken := statusServer(t, http.StatusInternalServerError, 0)
	slow := statusServer(t, http.StatusOK, 300*time.Millisecond)
	dead := statusServer(t, http.StatusOK, 0)
	deadURL := dead.URL
	dead.Close() // nothing listening now: connection refused

	tests := []struct {
		name       string
		url        string
		slowAfter  time.Duration
		wantStatus Status
		wantDetail string
	}{
		{"healthy ollama", up.URL, 0, StatusUp, "HTTP 200"},
		{"rate limited kimi", limited.URL, 0, StatusDegraded, "rate limited"},
		{"server error", broken.URL, 0, StatusDegraded, "HTTP 500"},
		{"slow but up", slow.URL, 50 * time.Millisecond, StatusDegraded, "slow"},
		{"connection refused", deadURL, 0, StatusDown, ""},
		{"garbage url", "://not a url", 0, StatusDown, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			checker := Checker{SlowAfter: tc.slowAfter}
			got := checker.Check(ctx, Target{Name: tc.name, Kind: KindHTTP, Address: tc.url})
			if got.Status != tc.wantStatus {
				t.Errorf("status = %q, want %q (detail: %s)", got.Status, tc.wantStatus, got.Detail)
			}
			if tc.wantDetail != "" && !strings.Contains(got.Detail, tc.wantDetail) {
				t.Errorf("detail = %q, want it to contain %q", got.Detail, tc.wantDetail)
			}
		})
	}
}

// A hung endpoint must be cut off by the context deadline, not by
// patience: this is the whole reason Check takes a context.
func TestCheckHTTPHonoursContextDeadline(t *testing.T) {
	t.Parallel()
	hanging := statusServer(t, http.StatusOK, 10*time.Second)

	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()

	start := time.Now()
	got := Checker{}.Check(ctx, Target{Name: "hang", Kind: KindHTTP, Address: hanging.URL})
	if got.Status != StatusDown {
		t.Errorf("status = %q, want down (detail: %s)", got.Status, got.Detail)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("check took %s; context deadline was not honoured", elapsed)
	}
}

func TestCheckHTTPDoesNotWaitForBody(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	got := Checker{}.Check(ctx, Target{Kind: KindHTTP, Address: srv.URL})
	if got.Status != StatusUp || ctx.Err() != nil {
		t.Fatalf("status = %s (%s), context = %v; want up without waiting for the body", got.Status, got.Detail, ctx.Err())
	}
}

func TestCheckCommand(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		command    string
		wantStatus Status
	}{
		{"true exits zero", "true", StatusUp},
		{"false exits non-zero", "false", StatusDegraded},
		{"missing binary", "definitely-not-a-real-binary-xyz", StatusDegraded},
		{"empty", "   ", StatusDown},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			got := Checker{}.Check(ctx, Target{Name: tc.name, Kind: KindCommand, Address: tc.command})
			if got.Status != tc.wantStatus {
				t.Errorf("status = %q, want %q (detail: %s)", got.Status, tc.wantStatus, got.Detail)
			}
		})
	}
}

func TestCheckTCP(t *testing.T) {
	t.Parallel()
	srv := statusServer(t, http.StatusOK, 0)
	addr := strings.TrimPrefix(srv.URL, "http://")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if got := (Checker{}).Check(ctx, Target{Name: "tcp-up", Kind: KindTCP, Address: addr}); got.Status != StatusUp {
		t.Errorf("live TCP target: status = %q, want up (%s)", got.Status, got.Detail)
	}
	// Port 1 on loopback: nothing should be listening there.
	if got := (Checker{}).Check(ctx, Target{Name: "tcp-down", Kind: KindTCP, Address: "127.0.0.1:1"}); got.Status != StatusDown {
		t.Errorf("dead TCP target: status = %q, want down (%s)", got.Status, got.Detail)
	}
}

func TestCheckCommandDeadline(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	got := Checker{}.Check(ctx, Target{Kind: KindCommand, Address: "sleep 10"})
	if got.Status != StatusDown || got.Detail != context.DeadlineExceeded.Error() {
		t.Errorf("status = %s (%s), want down with deadline exceeded", got.Status, got.Detail)
	}
}

func TestCheckCommandBoundsPipeWait(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "probe.sh")
	if err := os.WriteFile(path, []byte("sleep 3 &\nprintf 'started\\n'\n"), 0600); err != nil {
		t.Fatal(err)
	}
	// Run without a context deadline: WaitDelay must still release the pipes.
	start := time.Now()
	got := Checker{}.Check(context.Background(), Target{Kind: KindCommand, Address: "sh " + path})
	if got.Status != StatusDegraded || !strings.Contains(got.Detail, "started") {
		t.Errorf("status = %s (%s), want degraded with captured output", got.Status, got.Detail)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("check waited %s for an inherited pipe", elapsed)
	}
}

func TestCommandOutputLimit(t *testing.T) {
	t.Parallel()
	var out commandOutput
	input := strings.Repeat("界", 4096)
	for range 2 {
		if n, err := out.Write([]byte(input)); err != nil || n != len(input) {
			t.Fatalf("Write = %d, %v; want %d, nil", n, err, len(input))
		}
	}
	if got := out.buf.String(); got != input[:4096] {
		t.Fatalf("captured %d bytes, want the first 4096", len(got))
	}
	want := strings.Repeat("界", 120) + "…"
	if got := firstLine(out.buf.String()); got != want || !utf8.ValidString(got) {
		t.Errorf("firstLine = %q, want %q", got, want)
	}
}

// CheckAll must run targets concurrently: three 300ms endpoints should
// finish in roughly 300ms total, not 900ms, and come back name-sorted.
func TestCheckAllIsConcurrentAndSorted(t *testing.T) {
	t.Parallel()
	var targets []Target
	for _, name := range []string{"charlie", "alpha", "bravo"} {
		srv := statusServer(t, http.StatusOK, 300*time.Millisecond)
		targets = append(targets, Target{Name: name, Kind: KindHTTP, Address: srv.URL})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	start := time.Now()
	results := Checker{SlowAfter: time.Minute}.CheckAll(ctx, targets)
	elapsed := time.Since(start)

	if elapsed > 700*time.Millisecond {
		t.Errorf("CheckAll took %s for 3×300ms targets; not concurrent?", elapsed)
	}
	wantOrder := []string{"alpha", "bravo", "charlie"}
	for i, want := range wantOrder {
		if results[i].Name != want {
			t.Errorf("results[%d].Name = %q, want %q (sorted)", i, results[i].Name, want)
		}
		if results[i].Status != StatusUp {
			t.Errorf("%s status = %q, want up", want, results[i].Status)
		}
	}
}

func TestParseConfig(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		json    string
		wantErr string
	}{
		{"valid", `{"targets":[{"name":"ollama","kind":"http","address":"http://localhost:11434/api/tags"}]}`, ""},
		{"valid IPv6 TCP and trailing whitespace", "{\"targets\":[{\"name\":\"local\",\"kind\":\"tcp\",\"address\":\"[::1]:8080\"}]}\n ", ""},
		{"valid TCP local port", `{"targets":[{"name":"local","kind":"tcp","address":":11434"}]}`, ""},
		{"valid HTTP maximum port", `{"targets":[{"name":"local","kind":"http","address":"http://[::1]:65535"}]}`, ""},
		{"valid TCP maximum port", `{"targets":[{"name":"local","kind":"tcp","address":":65535"}]}`, ""},
		{"valid TCP service name", `{"targets":[{"name":"local","kind":"tcp","address":"localhost:http"}]}`, ""},
		{"HTTP port too high", `{"targets":[{"name":"a","kind":"http","address":"http://localhost:65536"}]}`, "HTTP port in 1-65535"},
		{"HTTP port zero", `{"targets":[{"name":"a","kind":"http","address":"http://localhost:0"}]}`, "HTTP port in 1-65535"},
		{"TCP port too high", `{"targets":[{"name":"a","kind":"tcp","address":"localhost:65536"}]}`, "TCP port in 1-65535"},
		{"TCP port zero", `{"targets":[{"name":"a","kind":"tcp","address":"localhost:0"}]}`, "TCP port in 1-65535"},
		{"TCP port negative", `{"targets":[{"name":"a","kind":"tcp","address":"localhost:-1"}]}`, "TCP port in 1-65535"},
		{"second document", `{"targets":[{"name":"a","kind":"command","address":"tmux ls"}]} {}`, "single JSON document"},
		{"trailing junk", `{"targets":[{"name":"a","kind":"command","address":"tmux ls"}]} junk`, "after first document"},
		{"relative URL", `{"targets":[{"name":"a","kind":"http","address":"/healthz"}]}`, "absolute HTTP or HTTPS URL"},
		{"URL credentials", `{"targets":[{"name":"a","kind":"http","address":"https://user@example.com"}]}`, "URL credentials"},
		{"missing TCP port", `{"targets":[{"name":"a","kind":"tcp","address":"localhost"}]}`, "TCP host:port"},
		{"no targets", `{"targets":[]}`, "no targets"},
		{"unknown kind", `{"targets":[{"name":"x","kind":"snmp","address":"host"}]}`, "unknown kind"},
		{"missing name", `{"targets":[{"kind":"tcp","address":"127.0.0.1:22"}]}`, "no name"},
		{"duplicate names", `{"targets":[
			{"name":"a","kind":"tcp","address":"127.0.0.1:1"},
			{"name":"a","kind":"tcp","address":"127.0.0.1:2"}]}`, "duplicate"},
		{"typo key rejected", `{"targets":[{"name":"a","kind":"tcp","adress":"127.0.0.1:1"}]}`, "unknown field"},
		{"not json", `{nope`, "parsing config"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cfg, err := ParseConfig(strings.NewReader(tc.json))
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("ParseConfig error = %v, want nil", err)
				}
				if len(cfg.Targets) != 1 {
					t.Errorf("got %d targets, want 1", len(cfg.Targets))
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("error = %v, want it to contain %q", err, tc.wantErr)
			}
		})
	}
}

func TestSummaryExitCode(t *testing.T) {
	t.Parallel()
	tests := []struct {
		summary Summary
		want    int
	}{
		{Summary{Up: 3}, 0},
		{Summary{Up: 2, Degraded: 1}, 1},
		{Summary{Up: 2, Down: 1}, 2},
		{Summary{Degraded: 1, Down: 1}, 2}, // down beats degraded
		{Summary{}, 0},
	}
	for _, tc := range tests {
		if got := tc.summary.ExitCode(); got != tc.want {
			t.Errorf("%+v.ExitCode() = %d, want %d", tc.summary, got, tc.want)
		}
	}
}

func TestDefaultTargetsAreValid(t *testing.T) {
	t.Parallel()
	for _, target := range DefaultTargets() {
		if err := target.Validate(); err != nil {
			t.Errorf("default target %q invalid: %v", target.Name, err)
		}
	}
}

// The handlers are tested through httptest.ResponseRecorder — no real
// port, no flakiness — which only works because Server.Handler returns
// the http.Handler interface rather than starting a listener itself.
func TestServerHandlers(t *testing.T) {
	t.Parallel()
	up := statusServer(t, http.StatusOK, 0)
	srv := Server{Targets: []Target{
		{Name: "ollama", Kind: KindHTTP, Address: up.URL},
		{Name: "tmux-swarm", Kind: KindCommand, Address: "true"},
	}}
	handler := srv.Handler()

	t.Run("api status json", func(t *testing.T) {
		t.Parallel()
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/status", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status code = %d, want 200", rec.Code)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("Cache-Control = %q, want no-store", got)
		}
		var rep report
		if err := json.NewDecoder(rec.Body).Decode(&rep); err != nil {
			t.Fatalf("decoding JSON: %v", err)
		}
		if rep.Summary.Up != 2 || len(rep.Results) != 2 {
			t.Errorf("summary = %+v, %d results; want 2 up", rep.Summary, len(rep.Results))
		}
	})

	t.Run("index page", func(t *testing.T) {
		t.Parallel()
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status code = %d, want 200", rec.Code)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("Cache-Control = %q, want no-store", got)
		}
		body := rec.Body.String()
		for _, want := range []string{"Pi swarm health", "ollama", "up"} {
			if !strings.Contains(body, want) {
				t.Errorf("index page missing %q", want)
			}
		}
	})

	t.Run("healthz", func(t *testing.T) {
		t.Parallel()
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
		if rec.Code != http.StatusOK || rec.Body.String() != "ok\n" {
			t.Errorf("healthz = %d %q, want 200 \"ok\\n\"", rec.Code, rec.Body.String())
		}
	})

	t.Run("wrong method rejected by mux", func(t *testing.T) {
		t.Parallel()
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/status", nil))
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("POST /api/status = %d, want 405", rec.Code)
		}
	})
}
