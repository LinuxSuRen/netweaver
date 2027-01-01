package api

import (
	"bytes"
	"encoding/json"
	"github.com/linuxsuren/netweaver/internal/discovery"
	"github.com/linuxsuren/netweaver/internal/store"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHealthAndTopology(t *testing.T) {
	s := &Server{Store: store.New(), Scanner: discovery.Scanner{Rules: []string{"127.0.0.1/32"}, Timeout: time.Millisecond}}
	h := s.Handler()
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("health status %d", rr.Code)
	}
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/v1/topology", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("topology status %d", rr.Code)
	}
}
func TestDiscoverRejectsOutOfScopeTarget(t *testing.T) {
	s := &Server{Store: store.New(), Scanner: discovery.Scanner{Rules: []string{"127.0.0.1/32"}, Timeout: time.Millisecond}}
	body, _ := json.Marshal(map[string][]string{"targets": {"198.51.100.10:22"}})
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/v1/jobs/discover", bytes.NewReader(body)))
	if rr.Code != http.StatusOK {
		t.Fatalf("discover status %d", rr.Code)
	}
	time.Sleep(20 * time.Millisecond)
	if len(s.Store.Events()) == 0 {
		t.Fatal("expected audit event")
	}
}
