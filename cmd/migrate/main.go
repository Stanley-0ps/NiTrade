// Migrate applies schema migrations to the database.
//
// Register every domain model below — GORM will create the tables and indexes
// (AutoMigrate is additive and safe to re-run). Prefer writing a dedicated
// migration tool/versioned SQL once the schema stabilises; AutoMigrate is ideal
// for the early stages of a project.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/yourusername/nitrade/internal/config"
	"github.com/yourusername/nitrade/internal/database"
	"github.com/yourusername/nitrade/pkg/logger"
)

// models lists the entities to (Auto)Migrate. Add e.g.:
//
//	var models = []any{
//		&model.Business{},
//		&model.Category{},
//	}
var models = []any{}

func main() {
	var configPath string
	flag.StringVar(&configPath, "config", "", "path to an optional YAML config file")
	flag.Parse()

	if len(models) == 0 {
		fmt.Fprintln(os.Stderr, "migrate: no models registered in cmd/migrate/main.go")
		os.Exit(1)
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		exit(err)
	}

	log, err := logger.New(logger.Config{
		Level:   cfg.Logger.Level,
		Format:  cfg.Logger.Format,
		NoColor: cfg.Logger.NoColor,
	})
	if err != nil {
		exit(err)
	}

	db, sqlDB, err := database.New(cfg.Database, log)
	if err != nil {
		exit(err)
	}
	defer func() {
		if err := sqlDB.Close(); err != nil {
			log.Error().Err(err).Msg("failed to close database pool")
		}
	}()

	if err := db.AutoMigrate(models...); err != nil {
		exit(fmt.Errorf("migrate: %w", err))
	}

	log.Info().Int("models", len(models)).Msg("migrations applied")
}

func exit(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
