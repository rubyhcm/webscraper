package config

import (
	"time"
)

type Config struct {
	OutputDir string        `mapstructure:"output_dir"`
	Headless  bool          `mapstructure:"headless"`
	Timeout   time.Duration `mapstructure:"timeout"`
	RateLimit time.Duration `mapstructure:"rate_limit"`
	UserAgent string        `mapstructure:"user_agent"`
	Selectors Selectors     `mapstructure:"selectors"`
}

type Selectors struct {
	Include []string `mapstructure:"include"`
	Exclude []string `mapstructure:"exclude"`
}

func DefaultConfig() *Config {
	return &Config{
		OutputDir: "./output",
		Headless:  true,
		Timeout:   30 * time.Second,
		RateLimit: 1 * time.Second,
		UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
		Selectors: Selectors{
			Include: []string{"main", ".main", ".content", "article", "section", "body"},
			Exclude: []string{"nav", "footer", ".sidebar", "script", "style", "iframe", "header", "aside"},
		},
	}
}
