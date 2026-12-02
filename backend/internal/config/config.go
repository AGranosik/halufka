// Package config parses and validates the process environment.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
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
	// defaultInvitationBaseURL is the base address of the invitation links when none is set
	// (REQ-R019).
	defaultInvitationBaseURL = "https://localhost:3443"
)

// Config is the validated runtime configuration.
type Config struct {
	DatabaseURL        string
	HTTPAddr           string
	CORSAllowedOrigins []string
	DBMaxConns         int32
	DBMinConns         int32
	LogLevel           slog.Level
	// InvitationBaseURL is the base address of the invitation links (REQ-R019). Links
	// are built on it, never on the address of the request.
	InvitationBaseURL string
	// TrustedProxy is the only connecting address whose X-Real-IP,
	// X-Forwarded-Proto and X-Forwarded-Host headers are believed. The zero
	// value trusts no address.
	TrustedProxy netip.Addr
}

// Load reads the configuration through getenv and reports every problem at
// once. Error text never contains the value of DATABASE_URL.
func Load(getenv func(string) string) (Config, error) {
	var errs []error
	cfg := Config{HTTPAddr: defaultHTTPAddr}
	if v := getenv("HTTP_ADDR"); v != "" {
		cfg.HTTPAddr = v
	}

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

	if cfg.InvitationBaseURL, err = invitationBaseURL(getenv("INVITATION_BASE_URL")); err != nil {
		errs = append(errs, err)
	}

	cfg.TrustedProxy = parseTrustedProxy(getenv("TRUSTED_PROXY_ADDR"), slog.Default())

	if err := errors.Join(errs...); err != nil {
		return Config{}, fmt.Errorf("invalid configuration: %w", err)
	}
	return cfg, nil
}

// parseTrustedProxy returns the proxy address to trust. An unset value trusts
// no address. An invalid value also trusts no address, and is logged as a
// warning instead of stopping the API (REQ-052). The address is normalised so
// that IPv4-mapped IPv6 and zoned forms compare equal to the plain address.
func parseTrustedProxy(raw string, logger *slog.Logger) netip.Addr {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return netip.Addr{}
	}
	addr, err := netip.ParseAddr(raw)
	if err != nil {
		logger.Warn("TRUSTED_PROXY_ADDR is not a valid IP address; trusting no proxy",
			slog.String("value", raw), slog.String("error", err.Error()))
		return netip.Addr{}
	}
	return addr.Unmap().WithZone("")
}

// invitationBaseURL returns the base address of the invitation links. A blank value is
// the default. Otherwise it must be an http or https address with a host and nothing
// after it: no path, no trailing slash, no query and no fragment, because a link is
// base + "#" + token (REQ-R019, REQ-R050).
func invitationBaseURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return defaultInvitationBaseURL, nil
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" ||
		u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil || u.Opaque != "" {
		return "", fmt.Errorf("INVITATION_BASE_URL must be an http or https address with a host and no path, got %q", raw)
	}
	return raw, nil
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
