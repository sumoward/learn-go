package health

import (
	"context"
	"encoding/json"
	"html/template"
	"net/http"
	"time"
)

// Server configures the status page and JSON API. Its Handler
// can be tested with httptest without opening a server socket.
type Server struct {
	Targets []Target
	Checker Checker
	// Timeout bounds one whole round of checks. Zero means 5s.
	Timeout time.Duration
}

func (s Server) timeout() time.Duration {
	if s.Timeout > 0 {
		return s.Timeout
	}
	return 5 * time.Second
}

// report is the JSON document /api/status returns.
type report struct {
	CheckedAt time.Time `json:"checked_at"`
	Summary   Summary   `json:"summary"`
	Results   []Result  `json:"results"`
}

func (s Server) runChecks(ctx context.Context) report {
	ctx, cancel := context.WithTimeout(ctx, s.timeout())
	defer cancel()
	results := s.Checker.CheckAll(ctx, s.Targets)
	return report{
		CheckedAt: time.Now().UTC(),
		Summary:   Summarize(results),
		Results:   results,
	}
}

// Handler builds the routes. Go 1.22's ServeMux understands method
// patterns ("GET /api/status"), so no third-party router is needed —
// a stdlib improvement that removed a whole category of dependency.
func (s Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.handleIndex)
	mux.HandleFunc("GET /api/status", s.handleAPIStatus)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		// Liveness of this process only; it deliberately does not
		// check targets, so an orchestrator does not kill the
		// messenger for reporting bad news.
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})
	return mux
}

func (s Server) handleAPIStatus(w http.ResponseWriter, r *http.Request) {
	rep := s.runChecks(r.Context())
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	// 200 even when targets are down: the API worked, the swarm is
	// the problem. The summary carries the bad news.
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(rep)
}

func (s Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	rep := s.runChecks(r.Context())
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	// html/template escapes every interpolated value, so a hostile or
	// merely odd target name/address cannot inject markup.
	if err := pageTemplate.Execute(w, rep); err != nil {
		http.Error(w, "rendering status page", http.StatusInternalServerError)
	}
}

// Financial Times-ish paper/ink/claret, per Brian's house style, kept
// to a few rules of CSS. Status is never colour-only: every row also
// carries the word up/degraded/down (see ACCESSIBILITY.md).
var pageTemplate = template.Must(template.New("status").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Pi swarm health</title>
<style>
  body { background:#fff1e5; color:#33302e; font-family:Georgia,serif;
         margin:2rem auto; max-width:44rem; padding:0 1rem; }
  h1 { font-size:1.8rem; border-bottom:2px solid #33302e; padding-bottom:.4rem; }
  table { border-collapse:collapse; width:100%; }
  th,td { text-align:left; padding:.45rem .6rem; border-bottom:1px solid #ccc1b7; }
  .up { color:#0d7680; font-weight:bold; }
  .degraded { color:#990f3d; font-weight:bold; }
  .down { color:#990f3d; font-weight:bold; text-transform:uppercase; }
  footer { margin-top:1rem; font-size:.9rem; color:#66605c; }
  code { font-size:.92em; }
</style>
</head>
<body>
<h1>Pi swarm health</h1>
<p>{{.Summary.Up}} up, {{.Summary.Degraded}} degraded, {{.Summary.Down}} down
   &middot; checked {{.CheckedAt.Format "15:04:05 UTC"}}</p>
<table>
<thead><tr><th>Target</th><th>Status</th><th>Detail</th><th>Latency</th></tr></thead>
<tbody>
{{range .Results}}
<tr>
  <td>{{.Name}}<br><code>{{.Address}}</code></td>
  <td class="{{.Status}}">{{.Status}}</td>
  <td>{{.Detail}}</td>
  <td>{{.LatencyMS}} ms</td>
</tr>
{{end}}
</tbody>
</table>
<footer>JSON: <a href="/api/status">/api/status</a> &middot;
learn-go sample app &middot; refresh to re-check.</footer>
</body>
</html>
`))
