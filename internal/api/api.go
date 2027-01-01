package api

import (
	"context"
	"embed"
	"encoding/json"
	"github.com/linuxsuren/netweaver/internal/discovery"
	"github.com/linuxsuren/netweaver/internal/model"
	"github.com/linuxsuren/netweaver/internal/store"
	"net/http"
	"time"
)

//go:embed dashboard.html
var assets embed.FS

type Server struct {
	Store   *store.Store
	Scanner discovery.Scanner
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/health", func(w http.ResponseWriter, r *http.Request) { write(w, map[string]string{"status": "ok"}) })
	mux.HandleFunc("/api/v1/topology", func(w http.ResponseWriter, r *http.Request) { write(w, s.Store.Topology()) })
	mux.HandleFunc("/api/v1/logs", func(w http.ResponseWriter, r *http.Request) { write(w, s.Store.Events()) })
	mux.HandleFunc("/api/v1/jobs", func(w http.ResponseWriter, r *http.Request) { write(w, s.Store.Jobs()) })
	mux.HandleFunc("/api/v1/jobs/discover", s.discover)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, assets, "dashboard.html")
	})
	return mux
}
func (s *Server) discover(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "method not allowed", 405)
		return
	}
	var req struct {
		Targets []string `json:"targets"`
	}
	if json.NewDecoder(r.Body).Decode(&req) != nil {
		http.Error(w, "invalid json", 400)
		return
	}
	id := time.Now().UTC().Format("20060102T150405.000000000Z")
	j := model.Job{ID: id, Type: "discover", Status: "running", StartedAt: ptr(time.Now().UTC())}
	s.Store.AddJob(j)
	go func() {
		for _, t := range req.Targets {
			n, err := s.Scanner.Scan(context.Background(), t)
			if err != nil {
				s.Store.Emit(model.Event{Time: time.Now().UTC(), Level: "warn", Message: err.Error(), JobID: id})
			} else {
				s.Store.Upsert(n)
				s.Store.Emit(model.Event{Time: time.Now().UTC(), Level: "info", Message: "discovered " + t, JobID: id})
			}
		}
		done := time.Now().UTC()
		s.Store.AddJob(model.Job{ID: id, Type: "discover", Status: "finished", Progress: 100, FinishedAt: &done})
	}()
	write(w, map[string]string{"job_id": id})
}
func ptr(t time.Time) *time.Time { return &t }
func write(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
