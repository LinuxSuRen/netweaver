package api

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/linuxsuren/netweaver/internal/discovery"
	"github.com/linuxsuren/netweaver/internal/store"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestAgentRegistrationSignatureAndReplay(t *testing.T) {
	secret := "test-secret"
	s := &Server{Store: store.New(), EnrollmentSecret: secret}
	ts := time.Now().Unix()
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(fmt.Sprintf("agent-1|nonce-1|%d", ts)))
	body, _ := json.Marshal(map[string]any{"id": "agent-1", "address": "127.0.0.1", "nonce": "nonce-1", "timestamp": ts, "signature": hex.EncodeToString(mac.Sum(nil))})
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/v1/agents/register", bytes.NewReader(body)))
	if rr.Code != http.StatusOK {
		t.Fatalf("register status %d: %s", rr.Code, rr.Body.String())
	}
	rr = httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/v1/agents/register", bytes.NewReader(body)))
	if rr.Code != http.StatusConflict {
		t.Fatalf("replay status %d", rr.Code)
	}
}

func TestAgentRevocationRequiresApproval(t *testing.T) {
	s := &Server{Store: store.New(), OperatorToken: "operator"}
	body, _ := json.Marshal(map[string]string{"id": "agent-x"})
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/v1/agents/revoke", bytes.NewReader(body)))
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("status %d", rr.Code)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/revoke", bytes.NewReader(body))
	req.Header.Set("X-Approval-Token", "operator")
	rr = httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status %d", rr.Code)
	}
	if !s.Store.IsRevoked("agent-x") {
		t.Fatal("agent not revoked")
	}
}

func TestMetrics(t *testing.T) {
	s := &Server{Store: store.New()}
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "netweaver_http_requests_total 1") {
		t.Fatalf("metrics: %d %s", rr.Code, rr.Body.String())
	}
}

func TestDiscoverAPIRequiresTokenWhenConfigured(t *testing.T) {
	s := &Server{Store: store.New(), Scanner: discovery.Scanner{Rules: []string{"127.0.0.1/32"}}, APIToken: "api-secret"}
	body, _ := json.Marshal(map[string][]string{"targets": {"127.0.0.1:1"}})
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/v1/jobs/discover", bytes.NewReader(body)))
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("status %d", rr.Code)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/jobs/discover", bytes.NewReader(body))
	req.Header.Set("X-API-Token", "api-secret")
	rr = httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status %d", rr.Code)
	}
}

func TestVersionEndpoint(t *testing.T) {
	s := &Server{Store: store.New()}
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/v1/version", nil))
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "version") {
		t.Fatalf("version response: %s", rr.Body.String())
	}
}
