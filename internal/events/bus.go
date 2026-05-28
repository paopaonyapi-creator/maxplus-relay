package events

import (
	"sync"
	"time"
)

type EventType int

const (
	EventRequest EventType = iota
	EventSuccess
	EventFailure
	EventFallback
	EventSkip
	EventHealthChange
	EventTraffic
)

func (t EventType) String() string {
	switch t {
	case EventRequest:
		return "request"
	case EventSuccess:
		return "success"
	case EventFailure:
		return "failure"
	case EventFallback:
		return "fallback"
	case EventSkip:
		return "skip"
	case EventHealthChange:
		return "health_change"
	case EventTraffic:
		return "traffic"
	default:
		return "unknown"
	}
}

type Event struct {
	Type       EventType `json:"type"`
	Time       time.Time `json:"time"`
	RequestID  string    `json:"request_id,omitempty"`
	Model      string    `json:"model,omitempty"`
	Endpoint   string    `json:"endpoint,omitempty"`
	Status     int       `json:"status,omitempty"`
	Latency    int64     `json:"latency_ms,omitempty"`
	Streaming  bool      `json:"streaming,omitempty"`
	Message    string    `json:"message,omitempty"`
	Payload    string    `json:"payload,omitempty"`
	Attempt    int       `json:"attempt,omitempty"`
	MaxRetries int       `json:"max_retries,omitempty"`
}

type Bus struct {
	mu          sync.RWMutex
	ring        []Event
	pos         int
	size        int
	subscribers map[int]chan Event
	nextID      int

	stats Stats
}

type Stats struct {
	TotalRequests  int64         `json:"total_requests"`
	TotalSuccess   int64         `json:"total_success"`
	TotalFailures  int64         `json:"total_failures"`
	TotalLatency   int64         `json:"-"`
	LatencyCount   int64         `json:"-"`
	AvgLatencyMs   int64         `json:"avg_latency_ms"`
	ActiveStreams  int64         `json:"active_streams"`
	Uptime         time.Duration `json:"-"`
	StartTime      time.Time     `json:"-"`
	UptimeSeconds  int64         `json:"uptime_seconds"`
	EventBreakdown map[string]int64 `json:"event_breakdown"`
}

func NewBus(ringSize int) *Bus {
	return &Bus{
		ring:        make([]Event, ringSize),
		size:        ringSize,
		subscribers: make(map[int]chan Event),
		stats:       Stats{StartTime: time.Now()},
	}
}

// Emit is non-blocking — drops if subscriber is full
func (b *Bus) Emit(e Event) {
	e.Time = time.Now()

	b.mu.Lock()
	b.ring[b.pos%b.size] = e
	b.pos++

	switch e.Type {
	case EventRequest:
		b.stats.TotalRequests++
	case EventSuccess:
		b.stats.TotalSuccess++
		if e.Latency > 0 {
			b.stats.TotalLatency += e.Latency
			b.stats.LatencyCount++
			b.stats.AvgLatencyMs = b.stats.TotalLatency / b.stats.LatencyCount
		}
	case EventFailure:
		b.stats.TotalFailures++
	}
	if b.stats.EventBreakdown == nil {
		b.stats.EventBreakdown = make(map[string]int64)
	}
	b.stats.EventBreakdown[e.Type.String()]++

	subs := make([]chan Event, 0, len(b.subscribers))
	for _, ch := range b.subscribers {
		subs = append(subs, ch)
	}
	b.mu.Unlock()

	for _, ch := range subs {
		select {
		case ch <- e:
		default: // drop — never block proxy
		}
	}
}

func (b *Bus) Subscribe() (int, chan Event) {
	b.mu.Lock()
	defer b.mu.Unlock()
	id := b.nextID
	b.nextID++
	ch := make(chan Event, 256)
	b.subscribers[id] = ch
	return id, ch
}

func (b *Bus) Unsubscribe(id int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if ch, ok := b.subscribers[id]; ok {
		close(ch)
		delete(b.subscribers, id)
	}
}

func (b *Bus) Stats() Stats {
	b.mu.RLock()
	defer b.mu.RUnlock()
	s := b.stats
	s.Uptime = time.Since(s.StartTime)
	s.UptimeSeconds = int64(s.Uptime.Seconds())
	return s
}

func (b *Bus) Recent(n int) []Event {
	b.mu.RLock()
	defer b.mu.RUnlock()
	total := b.pos
	if total == 0 {
		return nil
	}
	if n > total {
		n = total
	}
	if n > b.size {
		n = b.size
	}
	events := make([]Event, n)
	for i := 0; i < n; i++ {
		idx := (total - n + i) % b.size
		events[i] = b.ring[idx]
	}
	return events
}
