package catalog

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type Kind string

const (
	KindApp    Kind = "app"
	KindBinary Kind = "bin"
)

type ScanPath struct {
	Path string `yaml:"path"`
	Kind Kind   `yaml:"kind"`
}

type Config struct {
	ScanPaths  []ScanPath `yaml:"scan_paths"`
	MaxDisplay int        `yaml:"max_display"`
}

func DefaultConfig() Config {
	return Config{
		ScanPaths: []ScanPath{
			{Path: "/Applications", Kind: KindApp},
			{Path: "~/Applications", Kind: KindApp},
			{Path: "~/.local/bin", Kind: KindBinary},
			{Path: "/opt/homebrew/bin", Kind: KindBinary},
		},
		MaxDisplay: 25,
	}
}

func ConfigPath() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "unq", "config.yaml"), nil
}

func LoadOrCreateConfig(verbose bool) (Config, string, error) {
	p, err := ConfigPath()
	if err != nil {
		return Config{}, "", err
	}

	if _, err := os.Stat(p); errors.Is(err, os.ErrNotExist) {
		cfg := DefaultConfig()
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return Config{}, "", err
		}
		data, err := yaml.Marshal(cfg)
		if err != nil {
			return Config{}, "", err
		}
		if err := os.WriteFile(p, data, 0o644); err != nil {
			return Config{}, "", err
		}
		if verbose {
			fmt.Printf("• config créée: %s\n", p)
		}
		return cfg, p, nil
	}

	data, err := os.ReadFile(p)
	if err != nil {
		return Config{}, "", err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, "", err
	}

	if cfg.MaxDisplay <= 0 {
		cfg.MaxDisplay = 25
	}
	if len(cfg.ScanPaths) == 0 {
		cfg.ScanPaths = DefaultConfig().ScanPaths
	}

	for i, sp := range cfg.ScanPaths {
		cfg.ScanPaths[i].Path = ExpandPath(sp.Path)
		cfg.ScanPaths[i].Kind = normalizeKind(sp.Kind)
	}

	return cfg, p, nil
}

func ExpandPath(p string) string {
	if p == "" {
		return p
	}
	if strings.HasPrefix(p, "~/") || p == "~" {
		home, err := os.UserHomeDir()
		if err == nil {
			if p == "~" {
				p = home
			} else {
				p = filepath.Join(home, strings.TrimPrefix(p, "~/"))
			}
		}
	}
	return os.ExpandEnv(p)
}

func normalizeKind(k Kind) Kind {
	s := strings.ToLower(strings.TrimSpace(string(k)))
	switch Kind(s) {
	case KindApp:
		return KindApp
	case KindBinary:
		return KindBinary
	default:
		return KindApp
	}
}
