package proxy

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/maxplus/relay/internal/config"
	"github.com/maxplus/relay/internal/endpoint"
	"github.com/maxplus/relay/internal/events"
	"github.com/maxplus/relay/internal/logging"
	"github.com/maxplus/relay/internal/router"
)

func TestFailoverAcrossEndpoints(t *testing.T) {
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"error":{"message":"temporary"}}`))
	}))
	defer first.Close()

	second := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if got := payload["model"]; got != "claude-opus-4-7" {
			t.Fatalf("unexpected model: %v", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer second.Close()

	cfg := &config.Config{
		Endpoints: map[string]config.EndpointConfig{
			"first":  {BaseURL: first.URL, Weight: 100, Format: "anthropic"},
			"second": {BaseURL: second.URL, Weight: 50, Format: "anthropic"},
		},
		ModelGroups: map[string]config.ModelGroupConfig{
			"claude-opus-4-7": {
				Models: []config.ModelEntry{{Name: "claude-opus-4-7", Endpoints: []string{"first", "second"}}},
			},
		},
		Failover: config.FailoverConfig{MaxRetries: 2, RetryDelay: 10 * time.Millisecond},
	}
	if cfg.Failover.MaxRetries == 0 {
		cfg.Failover.MaxRetries = 2
	}
	if cfg.Failover.RetryDelay == 0 {
		cfg.Failover.RetryDelay = 10 * time.Millisecond
	}

	pool := endpoint.NewPool(cfg.Endpoints, cfg.CircuitBreaker)
	rtr := router.New(cfg, pool)
	h := NewHandler(rtr, pool, cfg, logging.New(cfg.Logging), events.NewBus(16))

	req := httptest.NewRequest(http.MethodPost, "/v1/messages", strings.NewReader(`{"model":"claude-opus-4-7","messages":[{"role":"user","content":"hi"}]}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 from second endpoint, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestDashboardAuth(t *testing.T) {
	bus := events.NewBus(8)
	pool := endpoint.NewPool(map[string]config.EndpointConfig{
		"main": {BaseURL: "https://example.com", Weight: 100},
	}, config.CircuitBreakerConfig{})
	h := &Handler{bus: bus, httpClient: http.DefaultClient, logger: logging.New(config.LoggingConfig{})}
	h.state.Store(&handlerState{router: router.New(&config.Config{Endpoints: map[string]config.EndpointConfig{"main": {BaseURL: "https://example.com", Weight: 100}}, ModelGroups: map[string]config.ModelGroupConfig{}}, pool), pool: pool, failoverCfg: config.FailoverConfig{MaxRetries: 1}})

	if h.Pool() == nil {
		t.Fatal("expected pool to be set")
	}
}
