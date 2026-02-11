package migrations

import (
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/file"
	"gorm.io/gorm"
)

type Config struct {
	MigrationsPath string // ex: "./migrations"
	DBName         string // ex: "socialmeli" (opcional, mas bom)
}

func Up(db *gorm.DB, cfg Config) error {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("migrations: get sql db from gorm: %w", err)
	}

	driver, err := postgres.WithInstance(sqlDB, &postgres.Config{
		DatabaseName: cfg.DBName,
	})
	if err != nil {
		return fmt.Errorf("migrations: create postgres driver: %w", err)
	}

	src, err := (&file.File{}).Open("file://" + cfg.MigrationsPath)
	if err != nil {
		return fmt.Errorf("migrations: open source: %w", err)
	}

	m, err := migrate.NewWithInstance("file", src, "postgres", driver)
	if err != nil {
		return fmt.Errorf("migrations: create migrate instance: %w", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migrations: up: %w", err)
	}

	return nil
}
