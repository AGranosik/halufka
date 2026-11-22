// Package config parses and validates the process environment.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
)

const (
	defaultHTTPAddr = ":8080"
	defaultMaxConns = 5
	defaultMinConns = 0
	defaultLogLevel = "info"
	minMaxConns     = 2
)

// Config is the validated runtime configuration.
type Config struct {
	DatabaseURL        string
	HTTPAddr           string
	CORSAllowedOrigins []string
	DBMaxConns         int32
	DBMinConns         int32
	LogLevel           slog.Level
}

// HTTPAddrFromEnv returns HTTP_ADDR or its default. It needs no other
// variable, so the healthcheck can run without DATABASE_URL.
func HTTPAddrFromEnv(getenv func(string) string) string {
	if v := getenv("HTTP_ADDR"); v != "" {
		return v
	}
	return defaultHTTPAddr
}

// Load reads the configuration through getenv and reports every problem at
// once. Error text never contains the value of DATABASE_URL.
func Load(getenv func(string) string) (Config, error) {
	var errs []error
	cfg := Config{HTTPAddr: HTTPAddrFromEnv(getenv)}

	cfg.DatabaseURL = getenv("DATABASE_URL")
	if cfg.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}

	var err error
	if cfg.DBMaxConns, err = intVar(getenv, "DB_MAX_CONNS", defaultMaxConns); err != nil {
		errs = append(errs, err)
	} else if cfg.DBMaxConns < minMaxConns {
		errs = append(errs, fmt.Errorf("DB_MAX_CONNS must be >= %d (headroom beyond the migrate lock connection), got %d", minMaxConns, cfg.DBMaxConns))
	}

	if cfg.DBMinConns, err = intVar(getenv, "DB_MIN_CONNS", defaultMinConns); err != nil {
		errs = append(errs, err)
	} else if cfg.DBMinConns < 0 {
		errs = append(errs, fmt.Errorf("DB_MIN_CONNS must be >= 0, got %d", cfg.DBMinConns))
	} else if cfg.DBMaxConns >= minMaxConns && cfg.DBMinConns > cfg.DBMaxConns {
		errs = append(errs, fmt.Errorf("DB_MIN_CONNS (%d) must be <= DB_MAX_CONNS (%d)", cfg.DBMinConns, cfg.DBMaxConns))
	}

	if cfg.LogLevel, err = logLevel(getenv("LOG_LEVEL")); err != nil {
		errs = append(errs, err)
	}

	if cfg.CORSAllowedOrigins, err = origins(getenv("CORS_ALLOWED_ORIGINS")); err != nil {
		errs = append(errs, err)
	}

	if err := errors.Join(errs...); err != nil {
		return Config{}, fmt.Errorf("invalid configuration: %w", err)
	}
	return cfg, nil
}

func intVar(getenv func(string) string, name string, def int32) (int32, error) {
	raw := getenv(name)
	if raw == "" {
		return def, nil
	}
	n, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("%s must be a 32-bit integer, got %q", name, raw)
	}
	return int32(n), nil
}

func logLevel(raw string) (slog.Level, error) {
	if raw == "" {
		raw = defaultLogLevel
	}
	switch strings.ToLower(raw) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	}
	return 0, fmt.Errorf("LOG_LEVEL must be one of debug, info, warn, error, got %q", raw)
}

func origins(raw string) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var (
		out  []string
		errs []error
	)
	for _, part := range strings.Split(raw, ",") {
		o := strings.TrimSpace(part)
		if err := checkOrigin(o); err != nil {
			errs = append(errs, err)
			continue
		}
		out = append(out, o)
	}
	return out, errors.Join(errs...)
}

func checkOrigin(o string) error {
	if o == "" {
		return errors.New("CORS_ALLOWED_ORIGINS contains an empty entry")
	}
	if o == "*" {
		return errors.New("CORS_ALLOWED_ORIGINS must not contain a wildcard")
	}
	u, err := url.Parse(o)
	if err != nil || u.Scheme == "" || u.Host == "" || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil || u.Opaque != "" {
		return fmt.Errorf("CORS_ALLOWED_ORIGINS entry %q must be scheme://host[:port] without a path", o)
	}
	return nil
}
