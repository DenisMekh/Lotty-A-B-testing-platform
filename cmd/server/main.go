package main

import (
	"log/slog"
	"os"

	"github.com/lotty-org/lotty/internal/config"
)

//go:generate go run github.com/swaggo/swag/cmd/swag@latest init -g cmd/server/main.go --parseDependency --parseInternal

// @title Lotty — платформа A/B-тестирования
// @version 1.0
// @description REST API для управления экспериментами, распределения трафика, сбора событий и автоматического контроля безопасности. Авторизация через заголовки X-User-ID и X-User-Role.
// @host localhost
// @BasePath /api/v1

func main() {
	cfg := config.Load()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: cfg.LogLevel,
	}))
	slog.SetDefault(logger)

	srv, err := NewServer(cfg, logger)
	if err != nil {
		logger.Error("failed to initialize server", slog.String("error", err.Error()))
		os.Exit(1)
	}

	srv.Run()
}
