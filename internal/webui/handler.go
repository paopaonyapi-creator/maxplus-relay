package webui

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/maxplus/relay/internal/config"
	"github.com/maxplus/relay/internal/endpoint"
	"github.com/maxplus/relay/internal/events"
	"gopkg.in/yaml.v3"
)

type Handler struct {
	bus      *events.Bus
	pool     atomic.Pointer[endpoint.Pool]
	username string
	password string
}

func NewHandler(bus *events.Bus, pool *endpoint.Pool, username, password string) *Handler {
	h := &Handler{bus: bus, username: username, password: password}
	h.pool.Store(pool)
	return h
}

func (h *Handler) SetPool(pool *endpoint.Pool) {
	h.pool.Store(pool)
}

func (h *Handler) authWrapper(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if h.username == "" && h.password == "" {
			next(w, r)
			return
		}
		user, pass, ok := r.BasicAuth()
		if !ok || user != h.username || pass != h.password {
			w.Header().Set("WWW-Authenticate", `Basic realm="MaxPlus Relay Dashboard"`)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/ui", h.authWrapper(h.serveDashboard))
	mux.HandleFunc("/ui/events", h.authWrapper(h.serveSSE))
	mux.HandleFunc("/ui/stats", h.authWrapper(h.serveStats))
	mux.HandleFunc("/ui/health", h.authWrapper(h.serveHealth))
	mux.HandleFunc("/ui/health/check", h.authWrapper(h.serveHealthCheck))
	mux.HandleFunc("/ui/request-trace", h.authWrapper(h.serveRequestTrace))
	mux.HandleFunc("/ui/get-config", h.authWrapper(h.serveGetConfig))
	mux.HandleFunc("/ui/save-config", h.authWrapper(h.serveSaveConfig))
	mux.HandleFunc("/ui/diagnostics", h.authWrapper(h.serveDiagnostics))
	mux.HandleFunc("/ui/set-env", h.authWrapper(h.serveSetEnv))
}

func (h *Handler) serveDashboard(w http.ResponseWriter, r *http.Request) {
	applySecurityHeaders(w)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	html := BuildDashboardHTML("")
	_, _ = w.Write([]byte(html))
}

func (h *Handler) serveSSE(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", 500)
		return
	}

	applySecurityHeaders(w)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	flusher.Flush()

	recent := h.bus.Recent(50)
	id, ch := h.bus.Subscribe()
	defer h.bus.Unsubscribe(id)

	for _, e := range recent {
		data, _ := json.Marshal(e)
		fmt.Fprintf(w, "data: %s\n\n", data)
	}
	flusher.Flush()

	for {
		select {
		case <-r.Context().Done():
			return
		case e, ok := <-ch:
			if !ok {
				return
			}
			data, _ := json.Marshal(e)
			fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
		}
	}
}

func (h *Handler) serveStats(w http.ResponseWriter, r *http.Request) {
	applySecurityHeaders(w)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(h.bus.Stats())
}

func (h *Handler) serveHealth(w http.ResponseWriter, r *http.Request) {
	applySecurityHeaders(w)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	eps := make([]map[string]any, 0)
	for _, ep := range h.pool.Load().All() {
		eps = append(eps, map[string]any{
			"id":          ep.ID,
			"status":      ep.Status().String(),
			"latency_ms":  ep.Latency().Milliseconds(),
			"circuit":     ep.Breaker().State().String(),
			"last_check":  ep.LastCheck().Format("15:04:05"),
			"weight":      ep.Weight,
			"format":      ep.Format,
			"base_url":    ep.BaseURL,
			"prefix":      ep.Prefix,
			"available":   ep.IsAvailable(),
		})
	}
	json.NewEncoder(w).Encode(eps)
}

func (h *Handler) serveSaveConfig(w http.ResponseWriter, r *http.Request) {
	applySecurityHeaders(w)
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]any{"success": false, "error": "Method not allowed"})
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{"success": false, "error": "Failed to read body"})
		return
	}

	var req struct {
		Config string `json:"config"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{"success": false, "error": "Invalid JSON"})
		return
	}

	if req.Config == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{"success": false, "error": "Config content cannot be empty"})
		return
	}

	err = os.WriteFile("config.yaml", []byte(req.Config), 0644)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]any{"success": false, "error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]any{"success": true})
}

func (h *Handler) serveDiagnostics(w http.ResponseWriter, r *http.Request) {
	applySecurityHeaders(w)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	baseUrlVal := getSystemEnv("ANTHROPIC_BASE_URL")
	apiKeyVal := getSystemEnv("MAXPLUS_API_KEY")

	relayActive := false
	if baseUrlVal != "" {
		if strings.Contains(baseUrlVal, "127.0.0.1:8080") || strings.Contains(baseUrlVal, "localhost:8080") {
			relayActive = true
		}
	}

	resp := map[string]any{
		"anthropic_base_url":    baseUrlVal,
		"maxplus_api_key_set":   apiKeyVal != "",
		"maxplus_api_key_val":   maskApiKey(apiKeyVal),
		"relay_active":          relayActive,
		"os":                    runtime.GOOS,
	}
	json.NewEncoder(w).Encode(resp)
}

func (h *Handler) serveSetEnv(w http.ResponseWriter, r *http.Request) {
	applySecurityHeaders(w)
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]any{"success": false, "error": "Method not allowed"})
		return
	}

	var req struct {
		Action string `json:"action"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{"success": false, "error": "Bad request"})
		return
	}

	var err error
	if runtime.GOOS == "windows" {
		var script string
		switch req.Action {
		case "on":
			script = `[Environment]::SetEnvironmentVariable("ANTHROPIC_BASE_URL", "http://127.0.0.1:8080", "User")`
		case "off":
			script = `[Environment]::SetEnvironmentVariable("ANTHROPIC_BASE_URL", "https://api.maxplus-ai.cc", "User")`
		case "reset":
			script = `[Environment]::SetEnvironmentVariable("MAXPLUS_API_KEY", $null, "User"); [Environment]::SetEnvironmentVariable("ANTHROPIC_BASE_URL", $null, "User"); [Environment]::SetEnvironmentVariable("ANTHROPIC_API_KEY", $null, "User"); [Environment]::SetEnvironmentVariable("ANTHROPIC_AUTH_TOKEN", $null, "User")`
		default:
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]any{"success": false, "error": "Invalid action"})
			return
		}
		cmd := exec.Command("powershell", "-NoProfile", "-Command", script)
		err = cmd.Run()
	} else {
		err = fmt.Errorf("persistent environment control is only supported on Windows User Registry")
	}

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]any{"success": false, "error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]any{"success": true})
}

func getSystemEnv(name string) string {
	if runtime.GOOS != "windows" {
		return os.Getenv(name)
	}
	cmd := exec.Command("powershell", "-NoProfile", "-Command", fmt.Sprintf("[Environment]::GetEnvironmentVariable('%s', 'User')", name))
	out, err := cmd.Output()
	if err != nil {
		return os.Getenv(name)
	}
	return strings.TrimSpace(string(out))
}

func maskApiKey(key string) string {
	if key == "" {
		return ""
	}
	if len(key) <= 8 {
		return "********"
	}
	return key[:4] + "..." + key[len(key)-4:]
}

func applySecurityHeaders(w http.ResponseWriter) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
}

func (h *Handler) serveGetConfig(w http.ResponseWriter, r *http.Request) {
	applySecurityHeaders(w)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	cfg, err := loadRawConfig("config.yaml")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]any{"success": false, "error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]any{
		"success": true,
		"config":  cfg,
	})
}

func loadRawConfig(path string) (*config.Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cfg := &config.Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (h *Handler) serveHealthCheck(w http.ResponseWriter, r *http.Request) {
	applySecurityHeaders(w)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]any{"success": false, "error": "Method not allowed"})
		return
	}

	eps := h.pool.Load().All()
	client := &http.Client{Timeout: 5 * time.Second}
	ctx := r.Context()

	type BenchmarkResult struct {
		ID        string `json:"id"`
		Status    string `json:"status"`
		LatencyMs int64  `json:"latency_ms"`
	}

	results := make([]BenchmarkResult, 0)
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, ep := range eps {
		wg.Add(1)
		go func(ep *endpoint.Endpoint) {
			defer wg.Done()

			url := ep.BaseURL + "/v1/messages"
			req, err := http.NewRequestWithContext(ctx, "OPTIONS", url, nil)
			if err != nil {
				ep.SetStatus(endpoint.StatusDown)
				mu.Lock()
				results = append(results, BenchmarkResult{ID: ep.ID, Status: "DOWN", LatencyMs: 0})
				mu.Unlock()
				return
			}

			start := time.Now()
			resp, err := client.Do(req)
			latency := time.Since(start)

			mu.Lock()
			defer mu.Unlock()

			if err != nil {
				ep.SetStatus(endpoint.StatusDown)
				results = append(results, BenchmarkResult{ID: ep.ID, Status: "DOWN", LatencyMs: 0})
				return
			}
			resp.Body.Close()

			ep.RecordLatency(latency)

			statusStr := "HEALTHY"
			switch {
			case resp.StatusCode >= 200 && resp.StatusCode < 400:
				if latency > 2*time.Second {
					ep.SetStatus(endpoint.StatusDegraded)
					statusStr = "DEGRADED"
				} else {
					ep.SetStatus(endpoint.StatusHealthy)
					ep.Breaker().Reset()
				}
			case resp.StatusCode >= 400 && resp.StatusCode < 500:
				ep.SetStatus(endpoint.StatusDegraded)
				statusStr = "DEGRADED"
			default:
				ep.SetStatus(endpoint.StatusDown)
				statusStr = "DOWN"
			}

			results = append(results, BenchmarkResult{
				ID:        ep.ID,
				Status:    statusStr,
				LatencyMs: latency.Milliseconds(),
			})
		}(ep)
	}

	wg.Wait()

	json.NewEncoder(w).Encode(map[string]any{
		"success": true,
		"results": results,
	})
}

func (h *Handler) serveRequestTrace(w http.ResponseWriter, r *http.Request) {
	applySecurityHeaders(w)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	id := r.URL.Query().Get("id")
	if id == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{"success": false, "error": "Missing request ID"})
		return
	}

	evs := make([]events.Event, 0)
	for _, ev := range h.bus.Recent(100) {
		if ev.RequestID == id {
			evs = append(evs, ev)
		}
	}

	json.NewEncoder(w).Encode(map[string]any{
		"success": true,
		"events":  evs,
	})
}
