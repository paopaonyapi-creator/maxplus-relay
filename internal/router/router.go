package router

import (
	"fmt"
	"sort"

	"github.com/maxplus/relay/internal/config"
	"github.com/maxplus/relay/internal/endpoint"
)

type ModelGroup struct {
	Name       string
	Candidates []endpoint.Candidate
	FallbackTo string
}

type Router struct {
	pool    *endpoint.Pool
	groups  map[string]*ModelGroup
	aliases map[string]string
}

func New(cfg *config.Config, pool *endpoint.Pool) *Router {
	r := &Router{
		pool:    pool,
		groups:  make(map[string]*ModelGroup, len(cfg.ModelGroups)),
		aliases: cfg.Aliases,
	}

	for groupName, groupCfg := range cfg.ModelGroups {
		mg := &ModelGroup{Name: groupName, FallbackTo: groupCfg.FallbackTo}
		for _, m := range groupCfg.Models {
			for _, epName := range m.Endpoints {
				ep := pool.Get(epName)
				if ep == nil {
					continue
				}
				mg.Candidates = append(mg.Candidates, endpoint.Candidate{
					Endpoint:  ep,
					ModelName: m.Name,
				})
			}
		}
		sort.Slice(mg.Candidates, func(i, j int) bool {
			return mg.Candidates[i].Endpoint.Weight > mg.Candidates[j].Endpoint.Weight
		})
		r.groups[groupName] = mg
	}

	return r
}

func (r *Router) ResolveAlias(model string) string {
	if target, ok := r.aliases[model]; ok {
		return target
	}
	return model
}

type ResolveResult struct {
	Candidates    []endpoint.Candidate
	GroupName     string
	FallbackUsed  bool
	OriginalModel string
}

func (r *Router) Resolve(model string) (*ResolveResult, error) {
	model = r.ResolveAlias(model)
	return r.resolve(model, model, 0)
}

func (r *Router) resolve(original, current string, depth int) (*ResolveResult, error) {
	if depth > 5 {
		return nil, fmt.Errorf("fallback chain too deep for model %q", original)
	}

	group, ok := r.groups[current]
	if !ok {
		return nil, fmt.Errorf("unknown model %q", current)
	}

	available := make([]endpoint.Candidate, 0, len(group.Candidates))
	for _, c := range group.Candidates {
		if c.Endpoint.IsAvailable() {
			available = append(available, c)
		}
	}

	if len(available) > 0 {
		return &ResolveResult{
			Candidates:    available,
			GroupName:     group.Name,
			FallbackUsed:  current != original,
			OriginalModel: original,
		}, nil
	}

	if group.FallbackTo != "" {
		return r.resolve(original, group.FallbackTo, depth+1)
	}

	return nil, fmt.Errorf("all endpoints unavailable for model %q", current)
}

func (r *Router) GroupCount() int {
	return len(r.groups)
}

func (r *Router) AliasCount() int {
	return len(r.aliases)
}

func (r *Router) ListModels() []map[string]any {
	models := make([]map[string]any, 0, len(r.groups))
	for name := range r.groups {
		models = append(models, map[string]any{
			"id":       name,
			"object":   "model",
			"owned_by": "maxplus-relay",
		})
	}
	for alias, target := range r.aliases {
		models = append(models, map[string]any{
			"id":       alias,
			"object":   "model",
			"owned_by": "maxplus-relay",
			"alias_of": target,
		})
	}
	return models
}
