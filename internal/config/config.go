package config

import (
	"fmt"
	"strings"

	"github.com/rs/zerolog/log"
	"github.com/spf13/viper"
)

type Config struct {
	DBUrl             string `mapstructure:"db_url"`
	SecretKey         string `mapstructure:"secret_key"`
	HTTPPort          int    `mapstructure:"http_port"`
	OverlaySubnet     string `mapstructure:"overlay_subnet"`
	CatalogURL        string `mapstructure:"catalog_url"`
	RegistrationToken string `mapstructure:"registration_token"`
	LogLevel          string `mapstructure:"log_level"`
	RedisURL          string `mapstructure:"redis_url"`
}

func Load() (*Config, error) {
	v := viper.New()

	v.SetDefault("http_port", 8080)
	v.SetDefault("overlay_subnet", "10.42.0.0/16")
	v.SetDefault("log_level", "info")

	v.SetEnvPrefix("KONTROL")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Explicit bindings required for Unmarshal to pick up env vars
	_ = v.BindEnv("db_url")
	_ = v.BindEnv("secret_key")
	_ = v.BindEnv("http_port")
	_ = v.BindEnv("overlay_subnet")
	_ = v.BindEnv("catalog_url")
	_ = v.BindEnv("registration_token")
	_ = v.BindEnv("log_level")
	_ = v.BindEnv("redis_url")

	v.SetConfigName("kontrol")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("/etc/kontrol")
	v.AddConfigPath("$HOME/.kontrol")

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("reading config file: %w", err)
		}
		log.Debug().Msg("no config file found, using env vars and defaults")
	}

	cfg := &Config{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("unmarshaling config: %w", err)
	}

	return cfg, nil
}
