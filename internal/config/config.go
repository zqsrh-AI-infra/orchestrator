package config

import (
	"fmt"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Registry RegistryConfig `mapstructure:"registry"`
	Health   HealthConfig   `mapstructure:"health"`
	Inference InferenceConfig `mapstructure:"inference"`
}

type ServerConfig struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
}

type RegistryConfig struct {
	CleanupInterval string `mapstructure:"cleanup_interval"`
}

type HealthConfig struct {
	CheckInterval string `mapstructure:"check_interval"`
	MaxFailures   int    `mapstructure:"max_failures"`
	Timeout       string `mapstructure:"timeout"`
}

type InferenceConfig struct {
	MaxRetries    int `mapstructure:"max_retries"`
	MaxConcurrent int `mapstructure:"max_concurrent"`
	Timeout       string `mapstructure:"timeout"`
}

func (s ServerConfig) Address() string {
	return fmt.Sprintf("%s:%d", s.Host, s.Port)
}

func Load(configPath string) (*Config, error) {
	viper.SetConfigFile(configPath)
	viper.SetConfigType("yaml")

	viper.SetDefault("server.host", "0.0.0.0")
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("health.check_interval", "5s")
	viper.SetDefault("health.max_failures", 2)
	viper.SetDefault("health.timeout", "5s")
	viper.SetDefault("inference.max_retries", 3)
	viper.SetDefault("inference.max_concurrent", 1000)
	viper.SetDefault("inference.timeout", "30s")

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &cfg, nil
}