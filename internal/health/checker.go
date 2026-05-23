package health

import (
	"context"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/maxplus/relay/internal/endpoint"
	"github.com/maxplus/relay/internal/logging"
)

type Checker struct {
	pool     atomic.Pointer[endpoint.Pool]
	interval time.Duration
	timeout  time.Duration
	logger   *logging.Logger
	client   *http.Client
}

func NewChecker(pool *endpoint.Pool, interval, timeout time.Duration, logger *logging.Logger) *Checker {
	c := &Checker{
		interval: interval,
		timeout:  timeout,
		logger:   logger,
		client:   &http.Client{Timeout: timeout},
	}
	c.pool.Store(pool)
	return c
}

func (c *Checker) SetPool(pool *endpoint.Pool) {
	c.pool.Store(pool)
}

func (c *Checker) Start(ctx context.Context) {
	c.CheckAll(ctx)

	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.CheckAll(ctx)
		}
	}
}

func (c *Checker) CheckAll(ctx context.Context) {
	for _, ep := range c.pool.Load().All() {
		select {
		case <-ctx.Done():
			return
		default:
		}
		c.checkEndpoint(ctx, ep)
	}
}

func (c *Checker) checkEndpoint(ctx context.Context, ep *endpoint.Endpoint) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	url := ep.BaseURL + "/v1/messages"
	req, err := http.NewRequestWithContext(ctx, "OPTIONS", url, nil)
	if err != nil {
		ep.SetStatus(endpoint.StatusDown)
		return
	}

	start := time.Now()
	resp, err := c.client.Do(req)
	latency := time.Since(start)

	if err != nil {
		ep.SetStatus(endpoint.StatusDown)
		c.logger.Debug("health check failed for %s: %v", ep.ID, err)
		return
	}
	defer resp.Body.Close()

	ep.RecordLatency(latency)

	switch {
	case resp.StatusCode >= 200 && resp.StatusCode < 400:
		if latency > 2*time.Second {
			ep.SetStatus(endpoint.StatusDegraded)
		} else {
			ep.SetStatus(endpoint.StatusHealthy)
			ep.Breaker().Reset()
		}
	case resp.StatusCode >= 400 && resp.StatusCode < 500:
		ep.SetStatus(endpoint.StatusDegraded)
	default:
		ep.SetStatus(endpoint.StatusDown)
	}
}
