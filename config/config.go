package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

var CFG *Config

// config.go

type Config struct {
	GitLabURL      string   `yaml:"gitlab_url"`
	GitLabToken    string   `yaml:"gitlab_token"`
	GroupWhitelist []string `yaml:"group_whitelist"` // 新增白名单字段
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	if cfg.GitLabToken == "" {
		return nil, os.ErrInvalid
	}
	if cfg.GitLabURL == "" {
		cfg.GitLabURL = "https://gitlab.com"
	}

	CFG = &cfg

	return &cfg, nil
}
