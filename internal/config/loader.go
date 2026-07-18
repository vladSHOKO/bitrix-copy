package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

func Load(configPath string) (LoadedConfig, error) {
	resolvedPath, err := resolveConfigPath(configPath)
	if err != nil {
		return LoadedConfig{}, err
	}

	data, err := os.ReadFile(resolvedPath)
	if err != nil {
		return LoadedConfig{}, fmt.Errorf("read config %s: %w", resolvedPath, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return LoadedConfig{}, fmt.Errorf("parse config %s: %w", resolvedPath, err)
	}

	if cfg.DebounceMs == 0 {
		cfg.DebounceMs = DefaultDebounceMs
	}

	if err := Validate(cfg); err != nil {
		return LoadedConfig{}, err
	}

	return LoadedConfig{
		Config:      cfg,
		Path:        resolvedPath,
		ProjectRoot: filepath.Dir(resolvedPath),
	}, nil
}

func Validate(cfg Config) error {
	if len(cfg.Mappings) == 0 {
		return fmt.Errorf("mappings must not be empty")
	}

	for index, mapping := range cfg.Mappings {
		if strings.TrimSpace(mapping.From) == "" {
			return fmt.Errorf("mapping %d: from must not be empty", index+1)
		}

		if strings.TrimSpace(mapping.To) == "" {
			return fmt.Errorf("mapping %d: to must not be empty", index+1)
		}

		if strings.Contains(mapping.To, "*") {
			return fmt.Errorf("mapping %d: to must not contain wildcard *", index+1)
		}
	}

	return nil
}

func resolveConfigPath(configPath string) (string, error) {
	if strings.TrimSpace(configPath) == "" {
		configPath = DefaultConfigName
	}

	absolutePath, err := filepath.Abs(configPath)
	if err != nil {
		return "", fmt.Errorf("resolve config path %s: %w", configPath, err)
	}

	return absolutePath, nil
}
