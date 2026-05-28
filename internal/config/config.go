package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server         ServerConfig               `yaml:"server"`
	Endpoints      map[string]EndpointConfig  `yaml:"endpoints"`
	Models         map[string][]string        `yaml:"models"`
	ModelGroups    map[string]ModelGroupConfig `yaml:"model_groups"`
	Aliases        map[string]string          `yaml:"aliases"`
	CircuitBreaker CircuitBreakerConfig       `yaml:"circuit_breaker"`
	HealthCheck    HealthCheckConfig          `yaml:"health_check"`
	Failover       FailoverConfig             `yaml:"failover"`
	Logging        LoggingConfig              `yaml:"logging"`
	Security       SecurityConfig             `yaml:"security"`
}

type ServerConfig struct {
	Listen           string        `yaml:"listen"`
	ReadTimeout      time.Duration `yaml:"read_timeout"`
	WriteTimeout     time.Duration `yaml:"write_timeout"`
	IdleTimeout      time.Duration `yaml:"idle_timeout"`
	GracefulShutdown time.Duration `yaml:"graceful_shutdown"`
	Username         string        `yaml:"username"`
	Password         string        `yaml:"password"`
}

type SecurityConfig struct {
	LocalKeys      map[string]string `yaml:"local_keys"`
	PrivacyMasking bool              `yaml:"privacy_masking"`
}

type EndpointConfig struct {
	BaseURL     string `yaml:"base_url"`
	Weight      int    `yaml:"weight"`
	ModelPrefix string `yaml:"model_prefix"`
	APIKey      string `yaml:"api_key"`
	Format      string `yaml:"format"` // "anthropic" (default) or "openai"
}

type ModelGroupConfig struct {
	Models     []ModelEntry `yaml:"models"`
	FallbackTo string       `yaml:"fallback_to,omitempty"`
}

type ModelEntry struct {
	Name      string   `yaml:"name"`
	Endpoints []string `yaml:"endpoints"`
}

type CircuitBreakerConfig struct {
	FailureThreshold int           `yaml:"failure_threshold"`
	SuccessThreshold int           `yaml:"success_threshold"`
	Timeout          time.Duration `yaml:"timeout"`
}

type HealthCheckConfig struct {
	Enabled  bool          `yaml:"enabled"`
	Interval time.Duration `yaml:"interval"`
	Timeout  time.Duration `yaml:"timeout"`
}

type FailoverConfig struct {
	MaxRetries    int           `yaml:"max_retries"`
	RetryDelay    time.Duration `yaml:"retry_delay"`
	RetryOnStatus []int         `yaml:"retry_on_status"`
}

type LoggingConfig struct {
	Level           string `yaml:"level"`
	Format          string `yaml:"format"`
	ShowHeaders     bool   `yaml:"show_headers"`
	ShowBodyPreview int    `yaml:"show_body_preview"`
	File            string `yaml:"file"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	expanded := os.Expand(string(data), os.Getenv)

	cfg := &Config{}
	if err := yaml.Unmarshal([]byte(expanded), cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	cfg.applyDefaults()

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}

	return cfg, nil
}

func (c *Config) applyDefaults() {
	if c.Server.Listen == "" {
		c.Server.Listen = "127.0.0.1:8080"
	}
	if c.Server.ReadTimeout == 0 {
		c.Server.ReadTimeout = 30 * time.Second
	}
	if c.Server.WriteTimeout == 0 {
		c.Server.WriteTimeout = 300 * time.Second
	}
	if c.Server.IdleTimeout == 0 {
		c.Server.IdleTimeout = 120 * time.Second
	}
	if c.Server.GracefulShutdown == 0 {
		c.Server.GracefulShutdown = 10 * time.Second
	}
	if c.CircuitBreaker.FailureThreshold == 0 {
		c.CircuitBreaker.FailureThreshold = 3
	}
	if c.CircuitBreaker.SuccessThreshold == 0 {
		c.CircuitBreaker.SuccessThreshold = 2
	}
	if c.CircuitBreaker.Timeout == 0 {
		c.CircuitBreaker.Timeout = 30 * time.Second
	}
	if c.HealthCheck.Interval == 0 {
		c.HealthCheck.Interval = 30 * time.Second
	}
	if c.HealthCheck.Timeout == 0 {
		c.HealthCheck.Timeout = 10 * time.Second
	}
	if c.Failover.MaxRetries == 0 {
		c.Failover.MaxRetries = 3
	}
	if c.Failover.RetryDelay == 0 {
		c.Failover.RetryDelay = 100 * time.Millisecond
	}
	if len(c.Failover.RetryOnStatus) == 0 {
		c.Failover.RetryOnStatus = []int{429, 503, 504}
	}
	if c.Logging.Level == "" {
		c.Logging.Level = "info"
	}
	if c.Logging.Format == "" {
		c.Logging.Format = "pretty"
	}
	if c.Aliases == nil {
		c.Aliases = make(map[string]string)
	}

	if len(c.Models) > 0 && len(c.ModelGroups) == 0 {
		c.ModelGroups = make(map[string]ModelGroupConfig, len(c.Models))
		for model, eps := range c.Models {
			modelName := model
			for _, epName := range eps {
				if ep, ok := c.Endpoints[epName]; ok && ep.ModelPrefix != "" {
					modelName = ep.ModelPrefix + model
				}
			}
			_ = modelName

			mg := ModelGroupConfig{}
			for _, epName := range eps {
				name := model
				if ep, ok := c.Endpoints[epName]; ok && ep.ModelPrefix != "" {
					name = ep.ModelPrefix + model
				}
				mg.Models = append(mg.Models, ModelEntry{
					Name:      name,
					Endpoints: []string{epName},
				})
			}
			c.ModelGroups[model] = mg
		}
	}
}

func (c *Config) validate() error {
	if len(c.Endpoints) == 0 {
		return fmt.Errorf("no endpoints configured")
	}
	for name, ep := range c.Endpoints {
		if ep.BaseURL == "" {
			return fmt.Errorf("endpoint %q: missing base_url", name)
		}
		if ep.Weight == 0 {
			ep.Weight = 50
			c.Endpoints[name] = ep
		}
	}
	for name, group := range c.ModelGroups {
		if len(group.Models) == 0 {
			return fmt.Errorf("model_group %q: no models defined", name)
		}
		for _, m := range group.Models {
			for _, epName := range m.Endpoints {
				if _, ok := c.Endpoints[epName]; !ok {
					return fmt.Errorf("model_group %q: model %q references unknown endpoint %q", name, m.Name, epName)
				}
			}
		}
		if group.FallbackTo != "" {
			if _, ok := c.ModelGroups[group.FallbackTo]; !ok {
				return fmt.Errorf("model_group %q: fallback_to %q does not exist", name, group.FallbackTo)
			}
		}
	}
	for alias, target := range c.Aliases {
		if _, ok := c.ModelGroups[target]; !ok {
			return fmt.Errorf("alias %q: target %q does not exist in model_groups", alias, target)
		}
	}
	return nil
}
