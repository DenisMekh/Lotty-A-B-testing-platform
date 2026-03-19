package config

import (
	"log/slog"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	DatabaseURL              string `mapstructure:"DATABASE_URL"`
	Port                     string `mapstructure:"PORT"`
	LogLevel                 slog.Level
	MaxExperimentsPerSubject int    `mapstructure:"MAX_EXPERIMENTS_PER_SUBJECT"`
	CooldownHours            int    `mapstructure:"COOLDOWN_HOURS"`
	ConflictSecret           string `mapstructure:"CONFLICT_SECRET"`
}

func Load() *Config {
	v := viper.New()

	v.SetDefault("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/lotty?sslmode=disable")
	v.SetDefault("PORT", "80")
	v.SetDefault("LOG_LEVEL", "info")
	v.SetDefault("MAX_EXPERIMENTS_PER_SUBJECT", 5)
	v.SetDefault("COOLDOWN_HOURS", 0)

	v.AutomaticEnv()

	v.SetConfigName(".env")
	v.SetConfigType("env")
	v.AddConfigPath(".")
	_ = v.ReadInConfig()

	return &Config{
		DatabaseURL:              v.GetString("DATABASE_URL"),
		Port:                     v.GetString("PORT"),
		LogLevel:                 parseLogLevel(v.GetString("LOG_LEVEL")),
		MaxExperimentsPerSubject: v.GetInt("MAX_EXPERIMENTS_PER_SUBJECT"),
		CooldownHours:            v.GetInt("COOLDOWN_HOURS"),
		ConflictSecret:           v.GetString("CONFLICT_SECRET"),
	}
}

func parseLogLevel(s string) slog.Level {
	switch strings.ToLower(s) {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
