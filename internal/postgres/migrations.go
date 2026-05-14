package postgres

import (
	"database/sql"
	"fmt"
	"path/filepath"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/rs/zerolog/log"
)

// RunMigrations выполняет все миграции, из директории migrations.
// Логирует начало, успешное завершение и ошибки миграции.
func RunMigrations(dbURL string) error {
	log.Info().Msg("migrations started")
	db, err := sql.Open("pgx", dbURL)
	if err != nil {
		log.Error().Err(err).Msg("failed to open db for migrations")
		return fmt.Errorf("open db: %w", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Error().Err(err).Msg("failed to ping db for migrations")
		return fmt.Errorf("ping db: %w", err)
	}

	migrationsPath := filepath.Join("migrations")
	if err := goose.Up(db, migrationsPath); err != nil {
		log.Error().Err(err).Msg("migrations failed")
		return fmt.Errorf("goose up: %w", err)
	}
	log.Info().Msg("migrations completed")
	return nil
}
