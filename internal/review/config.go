package review

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// ErrConfig is a usage error: an invalid review section in .archon/config.yaml.
var ErrConfig = errors.New("invalid review config")

const (
	maxConfigLeaves = 50
	maxConfigBytes  = 200
)

// configCats maps the config key to the category it extends.
var configCats = map[string]string{"data": catData, "security": catSecurity,
	"shared_contracts": catContract, "concurrency": catConc, "delivery": catDelivery}

// Config is the additive review configuration: it can only add patterns.
type Config struct {
	Paths   Extra
	Signals map[string][]*regexp.Regexp
}

// LoadConfig reads the review section of dir/.archon/config.yaml. A missing
// file or section is the empty configuration.
func LoadConfig(dir string) (*Config, error) {
	data, err := os.ReadFile(filepath.Join(dir, ".archon", "config.yaml"))
	if errors.Is(err, os.ErrNotExist) {
		return &Config{}, nil
	} else if err != nil {
		return nil, err
	}
	return parseConfig(data)
}

func cfgErr(path, format string, a ...any) error {
	return fmt.Errorf("%w: %s: %s", ErrConfig, path, fmt.Sprintf(format, a...))
}

func parseConfig(data []byte) (*Config, error) {
	var doc struct {
		Review yaml.Node `yaml:"review"`
	}
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("%w: config.yaml: %v", ErrConfig, err)
	}
	cfg := &Config{Paths: Extra{}, Signals: map[string][]*regexp.Regexp{}}
	n := &doc.Review
	if n.Kind == 0 || n.Tag == "!!null" {
		return cfg, nil
	}
	if err := checkKeys(n, "review", "add"); err != nil {
		return nil, err
	}
	for i := 0; i < len(n.Content); i += 2 {
		add := n.Content[i+1]
		if add.Tag == "!!null" {
			continue
		}
		if err := checkKeys(add, "review.add", "data", "security", "shared_contracts", "concurrency", "delivery"); err != nil {
			return nil, err
		}
		for j := 0; j < len(add.Content); j += 2 {
			key, cat := add.Content[j].Value, add.Content[j+1]
			if cat.Tag == "!!null" {
				continue
			}
			p := "review.add." + key
			if err := checkKeys(cat, p, "paths", "signals"); err != nil {
				return nil, err
			}
			for k := 0; k < len(cat.Content); k += 2 {
				leaf := cat.Content[k].Value
				items, err := leafItems(cat.Content[k+1], p+"."+leaf)
				if err != nil {
					return nil, err
				}
				for idx, it := range items {
					at := fmt.Sprintf("%s.%s[%d]", p, leaf, idx)
					if leaf == "paths" {
						if bad := badGlob(it); bad != "" {
							return nil, cfgErr(at, "%s", bad)
						}
						cfg.Paths[configCats[key]] = append(cfg.Paths[configCats[key]], it)
					} else {
						re, err := regexp.Compile(it)
						if err != nil {
							return nil, cfgErr(at, "invalid RE2: %v", err)
						}
						cfg.Signals[configCats[key]] = append(cfg.Signals[configCats[key]], re)
					}
				}
			}
		}
	}
	return cfg, nil
}

// checkKeys requires n to be a mapping whose keys are all allowed.
func checkKeys(n *yaml.Node, path string, allowed ...string) error {
	if n.Kind != yaml.MappingNode {
		return cfgErr(path, "must be a mapping")
	}
	for i := 0; i < len(n.Content); i += 2 {
		k := n.Content[i].Value
		ok := false
		for _, a := range allowed {
			ok = ok || a == k
		}
		if !ok {
			return cfgErr(path+"."+k, "not allowed (the review section can only add; allowed: %s)", strings.Join(allowed, ", "))
		}
	}
	return nil
}

func leafItems(n *yaml.Node, path string) ([]string, error) {
	if n.Tag == "!!null" {
		return nil, nil
	}
	if n.Kind != yaml.SequenceNode {
		return nil, cfgErr(path, "must be a list of strings")
	}
	if len(n.Content) > maxConfigLeaves {
		return nil, cfgErr(path, "more than %d entries", maxConfigLeaves)
	}
	var out []string
	for i, c := range n.Content {
		if c.Kind != yaml.ScalarNode || c.Value == "" || len(c.Value) > maxConfigBytes {
			return nil, cfgErr(fmt.Sprintf("%s[%d]", path, i), "must be a non-empty string of at most %d bytes", maxConfigBytes)
		}
		out = append(out, c.Value)
	}
	return out, nil
}

// badGlob explains why a glob is unusable; "" means valid.
func badGlob(g string) string {
	switch {
	case strings.HasPrefix(g, "/"):
		return "glob must be relative"
	case strings.ContainsAny(g, "\\[]{}\x00"):
		return "unsupported glob syntax"
	}
	for _, seg := range strings.Split(g, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return "glob has an empty, . or .. segment and can never match"
		}
	}
	return ""
}
