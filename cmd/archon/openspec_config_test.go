package main

import (
	"os"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestRepoOpenspecConfig_Parses(t *testing.T) {
	data, err := os.ReadFile("../../openspec/config.yaml")
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	var cfg struct {
		Rules   map[string][]string `yaml:"rules"`
		Testing struct {
			StrictTDD bool   `yaml:"strict_tdd"`
			Runner    string `yaml:"runner"`
		} `yaml:"testing"`
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		t.Fatalf("parse config: %v", err)
	}
	if cfg.Testing.Runner != "go test ./..." {
		t.Errorf("testing.runner = %q, want %q", cfg.Testing.Runner, "go test ./...")
	}
	if cfg.Testing.StrictTDD {
		t.Error("testing.strict_tdd = true, want false")
	}
}
