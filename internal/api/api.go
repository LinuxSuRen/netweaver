package api

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/linuxsuren/netweaver/internal/discovery"
	"github.com/linuxsuren/netweaver/internal/model"
	"github.com/linuxsuren/netweaver/internal/store"
	"github.com/linuxsuren/netweaver/internal/version"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed dashboard.html
var assets embed.FS

type Server struct {
	Store            *store.Store
	Scanner          discovery.Scanner
	EnrollmentSecret string
	OperatorToken    string
	APIToken         string
	nonceMu          sync.Mutex
	seenNonces       map[string]time.Time
	requests         atomic.Uint64
	discoveries      atomic.Uint64
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		fmt.Fprintf(w, "netweaver_http_requests_total %d\nnetweaver_discovery_jobs_total %d\n", s.requests.Load(), s.discoveries.Load())
	})
	mux.HandleFunc("/api/v1/version", func(w http.ResponseWriter, r *http.Request) { write(w, map[string]string{"version": version.String()}) })
	mux.HandleFunc("/api/v1/health", func(w http.ResponseWriter, r *http.Request) { write(w, map[string]string{"status": "ok"}) })
	mux.HandleFunc("/api/v1/topology", func(w http.ResponseWriter, r *http.Request) { write(w, s.Store.Topology()) })
	mux.HandleFunc("/api/v1/logs", func(w http.ResponseWriter, r *http.Request) { write(w, s.Store.Events()) })
	mux.HandleFunc("/api/v1/jobs", func(w http.ResponseWriter, r *http.Request) { write(w, s.Store.Jobs()) })
	mux.HandleFunc("/api/v1/agents/revoke", s.revokeAgent)
	mux.HandleFunc("/api/v1/agents", func(w http.ResponseWriter, r *http.Request) { write(w, s.Store.Agents()) })
	mux.HandleFunc("/api/v1/agents/register", s.registerAgent)
	mux.HandleFunc("/api/v1/jobs/discover", s.discover)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, assets, "dashboard.html")
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { s.requests.Add(1); mux.ServeHTTP(w, r) })
}
func (s *Server) discover(w http.ResponseWriter, r *http.Request) {
	if s.APIToken != "" && r.Header.Get("X-API-Token") != s.APIToken {
		http.Error(w, "api token required", http.StatusUnauthorized)
		return
	}
	s.discoveries.Add(1)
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

func (s *Server) registerAgent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ID, Address, Nonce, Signature string
		Timestamp                     int64
	}
	if json.NewDecoder(r.Body).Decode(&req) != nil || req.ID == "" || req.Nonce == "" || req.Signature == "" || req.Timestamp == 0 {
		http.Error(w, "invalid registration", http.StatusBadRequest)
		return
	}
	if time.Since(time.Unix(req.Timestamp, 0)) > 5*time.Minute || time.Since(time.Unix(req.Timestamp, 0)) < -5*time.Minute {
		http.Error(w, "registration expired", http.StatusUnauthorized)
		return
	}
	s.nonceMu.Lock()
	if s.seenNonces == nil {
		s.seenNonces = map[string]time.Time{}
	}
	for k, t := range s.seenNonces {
		if time.Since(t) > 10*time.Minute {
			delete(s.seenNonces, k)
		}
	}
	if _, ok := s.seenNonces[req.ID+"|"+req.Nonce]; ok {
		s.nonceMu.Unlock()
		http.Error(w, "nonce already used", http.StatusConflict)
		return
	}
	s.nonceMu.Unlock()
	mac := hmac.New(sha256.New, []byte(s.EnrollmentSecret))
	mac.Write([]byte(strings.Join([]string{req.ID, req.Nonce, fmt.Sprint(req.Timestamp)}, "|")))
	expected := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(strings.ToLower(req.Signature)), []byte(expected)) {
		http.Error(w, "invalid signature", http.StatusUnauthorized)
		return
	}
	a := model.Agent{ID: req.ID, Address: req.Address, RegisteredAt: time.Now().UTC(), LastSeen: time.Now().UTC()}
	if err := s.Store.RegisterAgent(a); err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	s.nonceMu.Lock()
	s.seenNonces[req.ID+"|"+req.Nonce] = time.Now().UTC()
	s.nonceMu.Unlock()
	s.Store.Emit(model.Event{Time: time.Now().UTC(), Level: "info", Message: "agent registered: " + req.ID})
	write(w, a)
}

func (s *Server) revokeAgent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}
	if s.OperatorToken == "" || r.Header.Get("X-Approval-Token") != s.OperatorToken {
		http.Error(w, "approval required", http.StatusUnauthorized)
		return
	}
	var req struct {
		ID string `json:"id"`
	}
	if json.NewDecoder(r.Body).Decode(&req) != nil || req.ID == "" {
		http.Error(w, "invalid agent id", 400)
		return
	}
	if err := s.Store.RevokeAgent(req.ID); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	s.Store.Emit(model.Event{Time: time.Now().UTC(), Level: "warn", Message: "agent revoked: " + req.ID})
	write(w, map[string]string{"status": "revoked", "id": req.ID})
}
