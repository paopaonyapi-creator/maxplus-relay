package metrics

import (
	"sync/atomic"
	"time"
)

type Snapshot struct {
	TotalRequests  int64 `json:"total_requests"`
	TotalSuccess   int64 `json:"total_success"`
	TotalFailures  int64 `json:"total_failures"`
	LatencySumNs   int64 `json:"-"`
	LatencyCount   int64 `json:"-"`
	AvgLatencyMs   int64 `json:"avg_latency_ms"`
	ActiveRequests int64 `json:"active_requests"`
}

type Metrics struct {
	TotalRequests  atomic.Int64
	TotalSuccess   atomic.Int64
	TotalFailures  atomic.Int64
	LatencySumNs   atomic.Int64
	LatencyCount   atomic.Int64
	ActiveRequests atomic.Int64
}

func (m *Metrics) Begin() func(status int, latency time.Duration) {
	m.ActiveRequests.Add(1)
	m.TotalRequests.Add(1)
	start := time.Now()
	return func(status int, latency time.Duration) {
		_ = start
		m.ActiveRequests.Add(-1)
		m.LatencySumNs.Add(int64(latency))
		m.LatencyCount.Add(1)
		if status < 400 {
			m.TotalSuccess.Add(1)
		} else {
			m.TotalFailures.Add(1)
		}
	}
}

func (m *Metrics) Snapshot() Snapshot {
	count := m.LatencyCount.Load()
	avg := int64(0)
	if count > 0 {
		avg = m.LatencySumNs.Load() / count / int64(time.Millisecond)
	}
	return Snapshot{
		TotalRequests:  m.TotalRequests.Load(),
		TotalSuccess:   m.TotalSuccess.Load(),
		TotalFailures:  m.TotalFailures.Load(),
		LatencySumNs:   m.LatencySumNs.Load(),
		LatencyCount:   count,
		AvgLatencyMs:   avg,
		ActiveRequests: m.ActiveRequests.Load(),
	}
}
