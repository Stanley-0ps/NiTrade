// Package database manages the PostgreSQL connection via GORM.
package database

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/rs/zerolog"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/yourusername/nitrade/internal/config"
)

// New opens a PostgreSQL connection through GORM and returns both the *gorm.DB
// (for queries/migrations) and the underlying *sql.DB (for pool control, ping
// and graceful shutdown). On any failure the partially-opened handles are
// closed before the error is returned.
func New(cfg config.DatabaseConfig, log zerolog.Logger) (*gorm.DB, *sql.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Name, cfg.SSLMode, cfg.Timezone,
	)

	logLevel, err := parseLogLevel(cfg.LogLevel)
	if err != nil {
		return nil, nil, err
	}

	gdb, err := gorm.Open(
		postgres.New(postgres.Config{
			DSN:                  dsn,
			PreferSimpleProtocol: true, // avoids the extra round-trip for prepared statements
		}),
		&gorm.Config{
			Logger:                 newZerologGormLogger(log, logLevel),
			SkipDefaultTransaction: true,
			PrepareStmt:            cfg.PrepareStmt,
		},
	)
	if err != nil {
		return nil, nil, fmt.Errorf("database: open postgres: %w", err)
	}

	sqlDB, err := gdb.DB()
	if err != nil {
		return nil, nil, fmt.Errorf("database: access *sql.DB: %w", err)
	}

	// Connection pool tuning — prevents connection leaks and unbounded growth.
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	sqlDB.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ConnectTimeout)
	defer cancel()
	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, nil, fmt.Errorf("database: ping postgres: %w", err)
	}

	log.Info().
		Str("host", cfg.Host).
		Int("port", cfg.Port).
		Str("database", cfg.Name).
		Str("sslmode", cfg.SSLMode).
		Msg("database connected")

	return gdb, sqlDB, nil
}

func parseLogLevel(s string) (gormlogger.LogLevel, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "warn":
		return gormlogger.Warn, nil
	case "silent":
		return gormlogger.Silent, nil
	case "error":
		return gormlogger.Error, nil
	case "info":
		return gormlogger.Info, nil
	default:
		return gormlogger.Silent, fmt.Errorf(
			"database: invalid log_level %q (want silent|error|warn|info)", s,
		)
	}
}

// gormWriter adapts Zerolog to the Writer interface GORM's logger expects.
type gormWriter struct {
	z     zerolog.Logger
	level gormlogger.LogLevel
}

func (w gormWriter) Printf(message string, args ...interface{}) {
	switch w.level {
	case gormlogger.Info:
		w.z.Debug().Msgf(message, args...)
	case gormlogger.Warn:
		w.z.Warn().Msgf(message, args...)
	case gormlogger.Error:
		w.z.Error().Msgf(message, args...)
	}
}

// newZerologGormLogger returns a GORM logger that routes through Zerolog while
// letting GORM apply its own log-level / slow-query filtering.
func newZerologGormLogger(z zerolog.Logger, level gormlogger.LogLevel) gormlogger.Interface {
	return gormlogger.New(
		gormWriter{z: z, level: level},
		gormlogger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  level,
			IgnoreRecordNotFoundError: true,
			ParameterizedQueries:      true,
			Colorful:                  false,
		},
	)
}
