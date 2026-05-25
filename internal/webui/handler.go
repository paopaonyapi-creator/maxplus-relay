package webui

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync/atomic"

	"github.com/maxplus/relay/internal/endpoint"
	"github.com/maxplus/relay/internal/events"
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
}

func (h *Handler) serveDashboard(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	html := strings.Replace(dashboardHTML, "{{API_KEY}}", apiKey, -1)
	w.Write([]byte(html))
}

func (h *Handler) serveSSE(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", 500)
		return
	}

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
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(h.bus.Stats())
}

func (h *Handler) serveHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	eps := make([]map[string]any, 0)
	for _, ep := range h.pool.Load().All() {
		eps = append(eps, map[string]any{
			"id":         ep.ID,
			"status":     ep.Status().String(),
			"latency_ms": ep.Latency().Milliseconds(),
			"circuit":    ep.Breaker().State().String(),
			"last_check": ep.LastCheck().Format("15:04:05"),
		})
	}
	json.NewEncoder(w).Encode(eps)
}
