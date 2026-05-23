package webui

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync/atomic"

	"github.com/maxplus/relay/internal/endpoint"
	"github.com/maxplus/relay/internal/events"
)

type Handler struct {
	bus  *events.Bus
	pool atomic.Pointer[endpoint.Pool]
}

func NewHandler(bus *events.Bus, pool *endpoint.Pool) *Handler {
	h := &Handler{bus: bus}
	h.pool.Store(pool)
	return h
}

func (h *Handler) SetPool(pool *endpoint.Pool) {
	h.pool.Store(pool)
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/ui", h.serveDashboard)
	mux.HandleFunc("/ui/events", h.serveSSE)
	mux.HandleFunc("/ui/stats", h.serveStats)
	mux.HandleFunc("/ui/health", h.serveHealth)
}

func (h *Handler) serveDashboard(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(dashboardHTML))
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
