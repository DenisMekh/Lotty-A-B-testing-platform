package migrate

import (
	"embed"
	"errors"
	"log/slog"
	"net/http"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/httpfs"
)

//go:embed migrations
var migrations embed.FS

func Run(databaseURL string, logger *slog.Logger) error {
	src, err := httpfs.New(http.FS(migrations), "migrations")
	if err != nil {
		return err
	}

	m, err := migrate.NewWithSourceInstance("httpfs", src, databaseURL)
	if err != nil {
		return err
	}
	defer m.Close()

	err = m.Up()
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	if errors.Is(err, migrate.ErrNoChange) {
		logger.Info("migrations up to date")
		return nil
	}
	logger.Info("migrations applied")
	return nil
}
