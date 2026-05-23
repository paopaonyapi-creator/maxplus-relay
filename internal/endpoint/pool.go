package endpoint

import (
	"os"
	"sort"

	"github.com/maxplus/relay/internal/config"
)

type Candidate struct {
	Endpoint  *Endpoint
	ModelName string
}

type Pool struct {
	endpoints map[string]*Endpoint
	sorted    []*Endpoint
}

func NewPool(endpoints map[string]config.EndpointConfig, cb config.CircuitBreakerConfig) *Pool {
	pool := &Pool{
		endpoints: make(map[string]*Endpoint, len(endpoints)),
	}
	for id, cfg := range endpoints {
		apiKey := os.Expand(cfg.APIKey, os.Getenv)
		ep := New(id, cfg.BaseURL, cfg.Weight, cfg.ModelPrefix, apiKey, cfg.Format,
			cb.FailureThreshold, cb.SuccessThreshold, cb.Timeout)
		pool.endpoints[id] = ep
	}
	pool.sorted = pool.sortedByWeight()
	return pool
}

func (p *Pool) Get(id string) *Endpoint {
	return p.endpoints[id]
}

func (p *Pool) All() []*Endpoint {
	return p.sorted
}

func (p *Pool) Count() int {
	return len(p.endpoints)
}

func (p *Pool) HealthyCount() int {
	count := 0
	for _, ep := range p.endpoints {
		if ep.IsAvailable() {
			count++
		}
	}
	return count
}

func (p *Pool) sortedByWeight() []*Endpoint {
	eps := make([]*Endpoint, 0, len(p.endpoints))
	for _, ep := range p.endpoints {
		eps = append(eps, ep)
	}
	sort.Slice(eps, func(i, j int) bool {
		return eps[i].Weight > eps[j].Weight
	})
	return eps
}
