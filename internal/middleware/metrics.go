package middleware

import (
	"fmt"
	"net/http"
	"sync/atomic"
	"time"
)

type Metrics struct {
	TotalRequests  atomic.Int64
	TotalSuccess   atomic.Int64
	TotalFailures  atomic.Int64
	LatencySum     atomic.Int64
	LatencyCount   atomic.Int64
}

func (m *Metrics) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.TotalRequests.Add(1)
		start := time.Now()

		rw := &responseWriter{ResponseWriter: w, statusCode: 200}
		next.ServeHTTP(rw, r)

		latency := time.Since(start)
		m.LatencySum.Add(int64(latency))
		m.LatencyCount.Add(1)

		if rw.statusCode < 400 {
			m.TotalSuccess.Add(1)
		} else {
			m.TotalFailures.Add(1)
		}
	})
}

func (m *Metrics) Summary() string {
	total := m.TotalRequests.Load()
	success := m.TotalSuccess.Load()
	failures := m.TotalFailures.Load()
	count := m.LatencyCount.Load()
	avgLatency := time.Duration(0)
	if count > 0 {
		avgLatency = time.Duration(m.LatencySum.Load() / count)
	}
	return fmt.Sprintf("requests=%d success=%d failures=%d avg_latency=%s",
		total, success, failures, avgLatency)
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
	written    bool
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	if !rw.written {
		rw.statusCode = 200
		rw.written = true
	}
	return rw.ResponseWriter.Write(b)
}

func (rw *responseWriter) WriteHeader(code int) {
	if rw.written {
		return
	}
	rw.statusCode = code
	rw.written = true
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Flush() {
	if f, ok := rw.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}
