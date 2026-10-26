package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"
)

// Load reads config.{APP_ENV}.yaml and fills secrets from the environment.
func Load() (*Config, error) {
	if err := loadDotEnv(); err != nil {
		return nil, err
	}
	env := strings.TrimSpace(os.Getenv("APP_ENV"))
	if env == "" {
		return nil, errors.New("APP_ENV is required")
	}
	path, err := resolveYAMLPath(env)
	if err != nil {
		return nil, err
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolving %s: %w", path, err)
	}
	raw, err := os.ReadFile(abs)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", abs, err)
	}
	var cfg Config
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", abs, err)
	}
	cfg.YAMLPath = abs
	cfg.Secrets = loadSecrets()
	if err := cfg.Validate(env); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func loadDotEnv() error {
	for _, p := range []string{".env", filepath.Join("..", ".env")} {
		st, err := os.Stat(p)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return err
		}
		if !st.IsDir() {
			return godotenv.Load(p)
		}
	}
	return nil
}

func resolveYAMLPath(env string) (string, error) {
	name := fmt.Sprintf("config.%s.yaml", env)
	candidates := []string{
		filepath.Join(".", "config", name),
		filepath.Join("..", "config", name),
	}
	var tried []string
	for _, p := range candidates {
		if abs, err := filepath.Abs(p); err == nil {
			tried = append(tried, abs)
		} else {
			tried = append(tried, p)
		}
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("config file %s not found (searched: %s)", name, strings.Join(tried, ", "))
}
