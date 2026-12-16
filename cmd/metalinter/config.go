package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/vibecoder5/lam/internal/deprecatedcheck"
	"github.com/vibecoder5/lam/internal/paramcheck"
	"gopkg.in/yaml.v3"
)

type config struct {
	Version string `yaml:"version"`
	Linters struct {
		Default  string   `yaml:"default"`
		Enable   []string `yaml:"enable"`
		Disable  []string `yaml:"disable"`
		Settings struct {
			Deprecatedcheck struct {
				Base            string   `yaml:"base"`
				ExcludePackages []string `yaml:"exclude-packages"`
			} `yaml:"deprecatedcheck"`
			Paramcheck struct {
				Max             int      `yaml:"max"`
				ExcludePackages []string `yaml:"exclude-packages"`
			} `yaml:"paramcheck"`
		} `yaml:"settings"`
	} `yaml:"linters"`
}

func loadConfig(path string) (config, error) {
	cfg := config{}
	cfg.Linters.Default = "all"
	cfg.Linters.Settings.Deprecatedcheck.Base = deprecatedcheck.DefaultBase
	cfg.Linters.Settings.Paramcheck.Max = paramcheck.DefaultMax
	if path == "" {
		var err error
		path, err = findConfig()
		if err != nil {
			return config{}, err
		}
		if path == "" {
			return cfg, nil
		}
	}
	file, err := os.Open(path)
	if err != nil {
		return config{}, err
	}
	defer file.Close()

	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)
	if err := decoder.Decode(&cfg); err != nil {
		return config{}, fmt.Errorf("%s: %w", path, err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err != nil {
			return config{}, fmt.Errorf("%s: %w", path, err)
		}
		return config{}, fmt.Errorf("%s: expected one YAML document", path)
	}
	if cfg.Version != "2" {
		return config{}, fmt.Errorf("%s: version must be \"2\"", path)
	}
	if cfg.Linters.Settings.Paramcheck.Max < 0 {
		return config{}, fmt.Errorf("%s: paramcheck.max must be non-negative", path)
	}
	for _, exclusion := range []struct {
		linter string
		dirs   []string
	}{
		{"deprecatedcheck", cfg.Linters.Settings.Deprecatedcheck.ExcludePackages},
		{"paramcheck", cfg.Linters.Settings.Paramcheck.ExcludePackages},
	} {
		for i, dir := range exclusion.dirs {
			if !filepath.IsLocal(dir) {
				return config{}, fmt.Errorf("%s: %s.exclude-packages entry %q must be a relative directory within the configuration directory", path, exclusion.linter, dir)
			}
			exclusion.dirs[i] = filepath.Join(filepath.Dir(path), dir)
		}
	}
	if cfg.Linters.Settings.Deprecatedcheck.Base == "" {
		return config{}, fmt.Errorf("%s: deprecatedcheck.base must not be empty", path)
	}
	return cfg, nil
}

func findConfig() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		for _, name := range []string{".metalinter.yml", ".metalinter.yaml"} {
			path := filepath.Join(dir, name)
			if _, err := os.Stat(path); err == nil {
				return path, nil
			} else if !errors.Is(err, fs.ErrNotExist) {
				return "", err
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", nil
		}
		dir = parent
	}
}

func (cfg config) enabledLinters(names []string) (map[string]bool, error) {
	enabled := make(map[string]bool, len(names))
	switch cfg.Linters.Default {
	case "all":
		for _, name := range names {
			enabled[name] = true
		}
	case "none":
		for _, name := range names {
			enabled[name] = false
		}
	default:
		return nil, fmt.Errorf("linters.default must be all or none")
	}
	for _, selection := range []struct {
		names   []string
		enabled bool
	}{
		{cfg.Linters.Enable, true},
		{cfg.Linters.Disable, false},
	} {
		for _, name := range selection.names {
			if _, known := enabled[name]; !known {
				return nil, fmt.Errorf("unknown linter %q", name)
			}
			enabled[name] = selection.enabled
		}
	}
	return enabled, nil
}
