package main

import (
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	assets "github.com/jackyng88/nkp-go-dashboard"
	"github.com/jackyng88/nkp-go-dashboard/internal/handlers"
	"github.com/jackyng88/nkp-go-dashboard/internal/version"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Parse templates.
	tmplFS, err := fs.Sub(assets.FS, "web/templates")
	if err != nil {
		log.Fatalf("templates fs: %v", err)
	}
	tmpl, err := template.ParseFS(tmplFS, "*.html")
	if err != nil {
		log.Fatalf("parse templates: %v", err)
	}

	staticFS, err := fs.Sub(assets.FS, "web/static")
	if err != nil {
		log.Fatalf("static fs: %v", err)
	}

	stats := handlers.NewStats()

	mux := http.NewServeMux()
	mux.HandleFunc("/", stats.Dashboard(tmpl))
	mux.HandleFunc("/api/status", stats.Status)
	mux.HandleFunc("/healthz", stats.Healthz)
	mux.HandleFunc("/readyz", stats.Readyz)
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           loggingMiddleware(mux),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("nkp-go-dashboard %s (%s) listening on :%s", version.Version, version.Commit, port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	// Graceful shutdown.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down...")
	_ = srv.Close()
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
	})
}
