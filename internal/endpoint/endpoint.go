package endpoint

import (
	"sync"
	"time"

	"github.com/maxplus/relay/internal/circuit"
)

type Status int

const (
	StatusHealthy  Status = iota
	StatusDegraded
	StatusDown
)

func (s Status) String() string {
	switch s {
	case StatusHealthy:
		return "HEALTHY"
	case StatusDegraded:
		return "DEGRADED"
	case StatusDown:
		return "DOWN"
	default:
		return "UNKNOWN"
	}
}

type Endpoint struct {
	ID      string
	BaseURL string
	Weight  int
	Prefix  string
	APIKey  string
	Format  string // "anthropic" or "openai"

	mu        sync.RWMutex
	status    Status
	latency   time.Duration
	lastCheck time.Time
	breaker   *circuit.Breaker
}

func New(id, baseURL string, weight int, prefix, apiKey, format string, cbFailure, cbSuccess int, cbTimeout time.Duration) *Endpoint {
	if format == "" {
		format = "anthropic"
	}
	return &Endpoint{
		ID:      id,
		BaseURL: baseURL,
		Weight:  weight,
		Prefix:  prefix,
		APIKey:  apiKey,
		Format:  format,
		status:  StatusHealthy,
		breaker: circuit.NewBreaker(cbFailure, cbSuccess, cbTimeout),
	}
}

func (e *Endpoint) Status() Status {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.status
}

func (e *Endpoint) SetStatus(s Status) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.status = s
}

func (e *Endpoint) Latency() time.Duration {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.latency
}

func (e *Endpoint) RecordLatency(d time.Duration) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.latency == 0 {
		e.latency = d
	} else {
		e.latency = time.Duration(float64(e.latency)*0.7 + float64(d)*0.3)
	}
	e.lastCheck = time.Now()
}

func (e *Endpoint) LastCheck() time.Time {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.lastCheck
}

func (e *Endpoint) Breaker() *circuit.Breaker {
	return e.breaker
}

func (e *Endpoint) IsAvailable() bool {
	return e.breaker.Allow()
}

