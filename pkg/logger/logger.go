// Package logger configures Zerolog as the application's logging backend.
//
// Use the JSON format in production (parseable by Loki/ELK/CloudWatch) and the
// console format in development for a readable, colored output.
package logger

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog"
)

// Formats accepted by Config.Format.
const (
	FormatJSON    = "json"
	FormatConsole = "console"
)

// Config describes the desired logger behaviour.
type Config struct {
	// Level is one of: trace, debug, info, warn, error, fatal, panic.
	Level string
	// Format is either "json" (default) or "console".
	Format string
	// NoColor disables ANSI colors in console output (files, CI, containers).
	NoColor bool
	// Output defaults to os.Stdout when nil.
	Output io.Writer
}

// New builds a zerolog.Logger from cfg. It also sets the global level so that
// libraries honouring zerolog's global state behave consistently.
func New(cfg Config) (zerolog.Logger, error) {
	level, err := zerolog.ParseLevel(strings.ToLower(cfg.Level))
	if err != nil {
		return zerolog.Logger{}, fmt.Errorf("logger: parse level %q: %w", cfg.Level, err)
	}

	out := cfg.Output
	if out == nil {
		out = os.Stdout
	}

	var writer io.Writer
	switch strings.ToLower(cfg.Format) {
	case FormatConsole:
		writer = zerolog.ConsoleWriter{
			Out:        out,
			TimeFormat: time.RFC3339,
			NoColor:    cfg.NoColor,
		}
	case "", FormatJSON:
		writer = out
	default:
		return zerolog.Logger{}, fmt.Errorf(
			"logger: unknown format %q (expected %q or %q)",
			cfg.Format, FormatJSON, FormatConsole,
		)
	}

	zerolog.SetGlobalLevel(level)

	return zerolog.New(writer).
		Level(level).
		With().
		Timestamp().
		Caller().
		Logger(), nil
}
