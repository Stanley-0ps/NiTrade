// Package config loads the application configuration using Viper.
//
// Precedence (lowest → highest):
//
//  1. built-in defaults
//  2. optional YAML file (e.g. config.yaml, or the path passed to Load)
//  3. `.env` file (loaded into the environment; never overrides existing vars)
//  4. process environment variables
//
// Nested keys map to environment variables by replacing "." with "_" and
// uppercasing, e.g. database.host ↔ DATABASE_HOST.
package config

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

// Config is the root configuration object for the NiTrade API.
type Config struct {
	App           AppConfig           `mapstructure:"app"`
	Server        ServerConfig        `mapstructure:"server"`
	Database      DatabaseConfig      `mapstructure:"database"`
	Redis         RedisConfig         `mapstructure:"redis"`
	Elasticsearch ElasticsearchConfig `mapstructure:"elasticsearch"`
	Logger        LoggerConfig        `mapstructure:"logger"`
}

// AppConfig holds application-wide metadata.
type AppConfig struct {
	Name        string `mapstructure:"name"`
	Environment string `mapstructure:"environment"`
	Version     string `mapstructure:"version"`
	Debug       bool   `mapstructure:"debug"`
}

// ServerConfig tunes the HTTP server and its graceful-shutdown behaviour.
type ServerConfig struct {
	Port              int           `mapstructure:"port"`
	ReadTimeout       time.Duration `mapstructure:"read_timeout"`
	WriteTimeout      time.Duration `mapstructure:"write_timeout"`
	ReadHeaderTimeout time.Duration `mapstructure:"read_header_timeout"`
	IdleTimeout       time.Duration `mapstructure:"idle_timeout"`
	ShutdownTimeout   time.Duration `mapstructure:"shutdown_timeout"`
}

// DatabaseConfig holds PostgreSQL/GORM connection settings.
type DatabaseConfig struct {
	Host            string        `mapstructure:"host"`
	Port            int           `mapstructure:"port"`
	User            string        `mapstructure:"user"`
	Password        string        `mapstructure:"password"`
	Name            string        `mapstructure:"name"`
	SSLMode         string        `mapstructure:"sslmode"`
	Timezone        string        `mapstructure:"timezone"`
	ConnectTimeout  time.Duration `mapstructure:"connect_timeout"`
	MaxOpenConns    int           `mapstructure:"max_open_conns"`
	MaxIdleConns    int           `mapstructure:"max_idle_conns"`
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`
	ConnMaxIdleTime time.Duration `mapstructure:"conn_max_idle_time"`
	LogLevel        string        `mapstructure:"log_level"`   // silent | error | warn | info
	PrepareStmt     bool          `mapstructure:"prepare_stmt"`
}

// RedisConfig holds the Redis client settings.
type RedisConfig struct {
	Addr            string        `mapstructure:"addr"`
	Password        string        `mapstructure:"password"`
	DB              int           `mapstructure:"db"`
	MaxRetries      int           `mapstructure:"max_retries"`
	PoolSize        int           `mapstructure:"pool_size"`
	MinIdleConns    int           `mapstructure:"min_idle_conns"`
	DialTimeout     time.Duration `mapstructure:"dial_timeout"`
	ReadTimeout     time.Duration `mapstructure:"read_timeout"`
	WriteTimeout    time.Duration `mapstructure:"write_timeout"`
	ConnMaxIdleTime time.Duration `mapstructure:"conn_max_idle_time"`
	PingTimeout     time.Duration `mapstructure:"ping_timeout"`
}

// ElasticsearchConfig holds the search-cluster connection settings. It is
// intentionally dependency-light today; the client can be wired once indexing
// and search are implemented.
type ElasticsearchConfig struct {
	Addresses []string `mapstructure:"addresses"` // one or more node URLs
	Username  string   `mapstructure:"username"`
	Password  string   `mapstructure:"password"`
	Sniff     bool     `mapstructure:"sniff"`
}

// LoggerConfig controls the Zerolog sink.
type LoggerConfig struct {
	Level   string `mapstructure:"level"`   // trace | debug | info | warn | error | fatal | panic
	Format  string `mapstructure:"format"`  // console | json
	NoColor bool   `mapstructure:"no_color"`
}

// setDefaults registers every known setting with a safe development default.
func setDefaults(v *viper.Viper) {
	v.SetDefault("app.name", "nitrade-api")
	v.SetDefault("app.environment", "development")
	v.SetDefault("app.version", "0.1.0")
	v.SetDefault("app.debug", false)

	v.SetDefault("server.port", 8080)
	v.SetDefault("server.read_timeout", "15s")
	v.SetDefault("server.write_timeout", "15s")
	v.SetDefault("server.read_header_timeout", "5s")
	v.SetDefault("server.idle_timeout", "60s")
	v.SetDefault("server.shutdown_timeout", "10s")

	v.SetDefault("database.host", "localhost")
	v.SetDefault("database.port", 5432)
	v.SetDefault("database.user", "nitrade")
	v.SetDefault("database.password", "nitrade")
	v.SetDefault("database.name", "nitrade")
	v.SetDefault("database.sslmode", "disable")
	v.SetDefault("database.timezone", "UTC")
	v.SetDefault("database.connect_timeout", "10s")
	v.SetDefault("database.max_open_conns", 25)
	v.SetDefault("database.max_idle_conns", 25)
	v.SetDefault("database.conn_max_lifetime", "1h")
	v.SetDefault("database.conn_max_idle_time", "5m")
	v.SetDefault("database.log_level", "warn")
	v.SetDefault("database.prepare_stmt", true)

	v.SetDefault("redis.addr", "localhost:6379")
	v.SetDefault("redis.password", "")
	v.SetDefault("redis.db", 0)
	v.SetDefault("redis.max_retries", 3)
	v.SetDefault("redis.pool_size", 100)
	v.SetDefault("redis.min_idle_conns", 10)
	v.SetDefault("redis.dial_timeout", "5s")
	v.SetDefault("redis.read_timeout", "3s")
	v.SetDefault("redis.write_timeout", "3s")
	v.SetDefault("redis.conn_max_idle_time", "5m")
	v.SetDefault("redis.ping_timeout", "5s")

	v.SetDefault("elasticsearch.addresses", []string{"http://localhost:9200"})
	v.SetDefault("elasticsearch.username", "")
	v.SetDefault("elasticsearch.password", "")
	v.SetDefault("elasticsearch.sniff", false)

	v.SetDefault("logger.level", "debug")
	v.SetDefault("logger.format", "console")
	v.SetDefault("logger.no_color", false)
}

// Load builds a *Config. configPath is optional; when empty the loader looks
// for config.yaml in "." and "./config". A missing file is not an error — the
// application runs on defaults plus environment variables.
func Load(configPath string) (*Config, error) {
	// Load .env into the process environment if present. Existing variables
	// (real environment) always win over the file.
	_ = godotenv.Load()

	v := viper.New()
	setDefaults(v)

	// database.host ↔ DATABASE_HOST
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	if configPath != "" {
		v.SetConfigFile(configPath)
	} else {
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		v.AddConfigPath(".")
		v.AddConfigPath("./config")
	}

	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) {
			return nil, fmt.Errorf("config: read file: %w", err)
		}
		// No config file present: defaults + environment are sufficient.
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("config: decode: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("config: validate: %w", err)
	}
	return &cfg, nil
}

// Validate performs sanity checks that catch obvious misconfiguration early.
func (c *Config) Validate() error {
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("server.port %d is out of range 1-65535", c.Server.Port)
	}
	if strings.TrimSpace(c.Database.Host) == "" {
		return errors.New("database.host must not be empty")
	}
	if strings.TrimSpace(c.Database.Name) == "" {
		return errors.New("database.name must not be empty")
	}
	if len(c.Elasticsearch.Addresses) == 0 {
		return errors.New("elasticsearch.addresses must contain at least one URL")
	}
	return nil
}
