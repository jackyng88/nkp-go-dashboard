package handlers

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"runtime"
	"sync/atomic"
	"time"

	"github.com/jackyng88/nkp-go-dashboard/internal/version"
)

// Stats tracks simple in-process metrics for the dashboard.
type Stats struct {
	startTime time.Time
	requests  atomic.Int64
}

func NewStats() *Stats { return &Stats{startTime: time.Now()} }

type statusResponse struct {
	App           string  `json:"app"`
	Version       string  `json:"version"`
	Commit        string  `json:"commit"`
	BuildDate     string  `json:"build_date"`
	Banner        string  `json:"banner"`
	Uptime        string  `json:"uptime"`
	UptimeSeconds float64 `json:"uptime_seconds"`
	Requests      int64   `json:"requests"`
	Goroutines    int     `json:"goroutines"`
	MemoryMB      float64 `json:"memory_mb"`
	GoVersion     string  `json:"go_version"`
	Hostname      string  `json:"hostname"`
	Timestamp     string  `json:"timestamp"`
}

func banner() string {
	if v := os.Getenv("BANNER"); v != "" {
		return v
	}
	return "Hello from NKP GitOps!"
}

func (s *Stats) Status(w http.ResponseWriter, r *http.Request) {
	s.requests.Add(1)
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	host, _ := os.Hostname()
	resp := statusResponse{
		App:           "nkp-go-dashboard",
		Version:       version.Version,
		Commit:        version.Commit,
		BuildDate:     version.Date,
		Banner:        banner(),
		Uptime:        time.Since(s.startTime).Round(time.Second).String(),
		UptimeSeconds: time.Since(s.startTime).Seconds(),
		Requests:      s.requests.Load(),
		Goroutines:    runtime.NumGoroutine(),
		MemoryMB:      float64(ms.Alloc) / 1024 / 1024,
		GoVersion:     runtime.Version(),
		Hostname:      host,
		Timestamp:     time.Now().UTC().Format(time.RFC3339),
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(resp)
}

func (s *Stats) Healthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func (s *Stats) Readyz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ready"))
}

// Dashboard serves the visual HTML page.
func (s *Stats) Dashboard(tmpl *template.Template) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.requests.Add(1)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		data := map[string]any{
			"Version": version.Version,
			"Commit":  version.Commit,
			"Banner":  banner(),
		}
		if err := tmpl.Execute(w, data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

// NotFound returns a small 404 page.
func NotFound(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	_, _ = fmt.Fprintf(w, "404 not found: %s\n", r.URL.Path)
}
