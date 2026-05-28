package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadLegacyModelsMigration(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	data := []byte(`
server:
  listen: "127.0.0.1:8080"
endpoints:
  main:
    base_url: "https://example.com"
models:
  claude-opus-4-7: [main]
`)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if _, ok := cfg.ModelGroups["claude-opus-4-7"]; !ok {
		t.Fatalf("expected legacy models to migrate to model_groups")
	}
}

func TestValidateUnknownAliasFails(t *testing.T) {
	cfg := &Config{
		Endpoints: map[string]EndpointConfig{
			"main": {BaseURL: "https://example.com"},
		},
		ModelGroups: map[string]ModelGroupConfig{
			"opus": {Models: []ModelEntry{{Name: "claude-opus-4-7", Endpoints: []string{"main"}}}},
		},
		Aliases: map[string]string{"bad": "missing"},
	}
	cfg.applyDefaults()
	if err := cfg.validate(); err == nil {
		t.Fatal("expected alias validation to fail")
	}
}
