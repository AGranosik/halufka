package config

import (
	"bytes"
	"log/slog"
	"net/netip"
	"reflect"
	"strings"
	"testing"
)

const testDSN = "postgres://halufka@localhost/halufka"

// testBase is the default invitation base address (REQ-R019).
const testBase = "https://localhost:3443"

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestLoad(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		env  map[string]string
		want Config
	}{
		{
			name: "defaults",
			env:  map[string]string{"DATABASE_URL": testDSN},
			want: Config{DatabaseURL: testDSN, HTTPAddr: ":8080", InvitationBaseURL: testBase, DBMaxConns: 5, DBMinConns: 0, LogLevel: slog.LevelInfo},
		},
		{
			name: "all set",
			env: map[string]string{
				"DATABASE_URL": testDSN, "HTTP_ADDR": "127.0.0.1:9000", "DB_MAX_CONNS": "10", "DB_MIN_CONNS": "2",
				"LOG_LEVEL": "DEBUG", "CORS_ALLOWED_ORIGINS": "http://a.test, https://b.test:8443",
			},
			want: Config{
				DatabaseURL: testDSN, HTTPAddr: "127.0.0.1:9000", InvitationBaseURL: testBase, DBMaxConns: 10, DBMinConns: 2, LogLevel: slog.LevelDebug,
				CORSAllowedOrigins: []string{"http://a.test", "https://b.test:8443"},
			},
		},
		{
			name: "max conns boundary 2",
			env:  map[string]string{"DATABASE_URL": testDSN, "DB_MAX_CONNS": "2"},
			want: Config{DatabaseURL: testDSN, HTTPAddr: ":8080", InvitationBaseURL: testBase, DBMaxConns: 2, LogLevel: slog.LevelInfo},
		},
		{
			name: "min equals max",
			env:  map[string]string{"DATABASE_URL": testDSN, "DB_MAX_CONNS": "3", "DB_MIN_CONNS": "3"},
			want: Config{DatabaseURL: testDSN, HTTPAddr: ":8080", InvitationBaseURL: testBase, DBMaxConns: 3, DBMinConns: 3, LogLevel: slog.LevelInfo},
		},
		{
			name: "duplicates tolerated",
			env:  map[string]string{"DATABASE_URL": testDSN, "CORS_ALLOWED_ORIGINS": "http://a.test,http://a.test"},
			want: Config{
				DatabaseURL: testDSN, HTTPAddr: ":8080", InvitationBaseURL: testBase, DBMaxConns: 5, LogLevel: slog.LevelInfo,
				CORSAllowedOrigins: []string{"http://a.test", "http://a.test"},
			},
		},
		{
			name: "blank cors is empty",
			env:  map[string]string{"DATABASE_URL": testDSN, "CORS_ALLOWED_ORIGINS": "  "},
			want: Config{DatabaseURL: testDSN, HTTPAddr: ":8080", InvitationBaseURL: testBase, DBMaxConns: 5, LogLevel: slog.LevelInfo},
		},
		{
			name: "level warn",
			env:  map[string]string{"DATABASE_URL": testDSN, "LOG_LEVEL": "warn"},
			want: Config{DatabaseURL: testDSN, HTTPAddr: ":8080", InvitationBaseURL: testBase, DBMaxConns: 5, LogLevel: slog.LevelWarn},
		},
		{
			name: "level error",
			env:  map[string]string{"DATABASE_URL": testDSN, "LOG_LEVEL": "error"},
			want: Config{DatabaseURL: testDSN, HTTPAddr: ":8080", InvitationBaseURL: testBase, DBMaxConns: 5, LogLevel: slog.LevelError},
		},
		{
			name: "trusted proxy IPv4",
			env:  map[string]string{"DATABASE_URL": testDSN, "TRUSTED_PROXY_ADDR": "172.28.0.10"},
			want: Config{
				DatabaseURL: testDSN, HTTPAddr: ":8080", InvitationBaseURL: testBase, DBMaxConns: 5, LogLevel: slog.LevelInfo,
				TrustedProxy: netip.MustParseAddr("172.28.0.10"),
			},
		},
		{
			name: "trusted proxy IPv4-mapped IPv6 is normalised",
			env:  map[string]string{"DATABASE_URL": testDSN, "TRUSTED_PROXY_ADDR": "::ffff:172.28.0.10"},
			want: Config{
				DatabaseURL: testDSN, HTTPAddr: ":8080", InvitationBaseURL: testBase, DBMaxConns: 5, LogLevel: slog.LevelInfo,
				TrustedProxy: netip.MustParseAddr("172.28.0.10"),
			},
		},
		{
			name: "trusted proxy surrounding spaces are trimmed",
			env:  map[string]string{"DATABASE_URL": testDSN, "TRUSTED_PROXY_ADDR": " 172.28.0.10 "},
			want: Config{
				DatabaseURL: testDSN, HTTPAddr: ":8080", InvitationBaseURL: testBase, DBMaxConns: 5, LogLevel: slog.LevelInfo,
				TrustedProxy: netip.MustParseAddr("172.28.0.10"),
			},
		},
		{
			name: "blank trusted proxy trusts none",
			env:  map[string]string{"DATABASE_URL": testDSN, "TRUSTED_PROXY_ADDR": "   "},
			want: Config{DatabaseURL: testDSN, HTTPAddr: ":8080", InvitationBaseURL: testBase, DBMaxConns: 5, LogLevel: slog.LevelInfo},
		},
		{
			name: "invitation base address is taken from configuration (REQ-R019)",
			env:  map[string]string{"DATABASE_URL": testDSN, "INVITATION_BASE_URL": "http://192.168.1.20:3443"},
			want: Config{DatabaseURL: testDSN, HTTPAddr: ":8080", InvitationBaseURL: "http://192.168.1.20:3443", DBMaxConns: 5, LogLevel: slog.LevelInfo},
		},
		{
			name: "blank invitation base address is the default",
			env:  map[string]string{"DATABASE_URL": testDSN, "INVITATION_BASE_URL": "   "},
			want: Config{DatabaseURL: testDSN, HTTPAddr: ":8080", InvitationBaseURL: testBase, DBMaxConns: 5, LogLevel: slog.LevelInfo},
		},
		{
			name: "invitation base address surrounding spaces are trimmed",
			env:  map[string]string{"DATABASE_URL": testDSN, "INVITATION_BASE_URL": " https://halufka.test "},
			want: Config{DatabaseURL: testDSN, HTTPAddr: ":8080", InvitationBaseURL: "https://halufka.test", DBMaxConns: 5, LogLevel: slog.LevelInfo},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := Load(env(tt.env))
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestLoadErrors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		env  map[string]string
		want string
	}{
		{"missing database url", map[string]string{}, "DATABASE_URL"},
		{"max conns 1", map[string]string{"DATABASE_URL": testDSN, "DB_MAX_CONNS": "1"}, "DB_MAX_CONNS must be >= 2"},
		{"max conns 0", map[string]string{"DATABASE_URL": testDSN, "DB_MAX_CONNS": "0"}, "DB_MAX_CONNS"},
		{"max conns negative", map[string]string{"DATABASE_URL": testDSN, "DB_MAX_CONNS": "-1"}, "DB_MAX_CONNS"},
		{"max conns abc", map[string]string{"DATABASE_URL": testDSN, "DB_MAX_CONNS": "abc"}, "DB_MAX_CONNS"},
		{"max conns overflow", map[string]string{"DATABASE_URL": testDSN, "DB_MAX_CONNS": "2147483648"}, "DB_MAX_CONNS"},
		{"min conns abc", map[string]string{"DATABASE_URL": testDSN, "DB_MIN_CONNS": "x"}, "DB_MIN_CONNS"},
		{"min conns negative", map[string]string{"DATABASE_URL": testDSN, "DB_MIN_CONNS": "-1"}, "DB_MIN_CONNS must be >= 0"},
		{"min above max", map[string]string{"DATABASE_URL": testDSN, "DB_MAX_CONNS": "3", "DB_MIN_CONNS": "4"}, "DB_MIN_CONNS (4) must be <= DB_MAX_CONNS (3)"},
		{"bad log level", map[string]string{"DATABASE_URL": testDSN, "LOG_LEVEL": "loud"}, "LOG_LEVEL"},
		{"cors wildcard", map[string]string{"DATABASE_URL": testDSN, "CORS_ALLOWED_ORIGINS": "*"}, "wildcard"},
		{"cors trailing slash", map[string]string{"DATABASE_URL": testDSN, "CORS_ALLOWED_ORIGINS": "http://a.test/"}, "without a path"},
		{"cors no scheme", map[string]string{"DATABASE_URL": testDSN, "CORS_ALLOWED_ORIGINS": "a.test"}, "without a path"},
		{"cors empty entry", map[string]string{"DATABASE_URL": testDSN, "CORS_ALLOWED_ORIGINS": "http://a.test,,http://b.test"}, "empty entry"},
		{"cors path", map[string]string{"DATABASE_URL": testDSN, "CORS_ALLOWED_ORIGINS": "http://a.test/x"}, "without a path"},
		{"invitation base trailing slash", map[string]string{"DATABASE_URL": testDSN, "INVITATION_BASE_URL": "https://a.test/"}, "INVITATION_BASE_URL"},
		{"invitation base with a path", map[string]string{"DATABASE_URL": testDSN, "INVITATION_BASE_URL": "https://a.test/rooms"}, "INVITATION_BASE_URL"},
		{"invitation base with a query", map[string]string{"DATABASE_URL": testDSN, "INVITATION_BASE_URL": "https://a.test?x=1"}, "INVITATION_BASE_URL"},
		{"invitation base no scheme", map[string]string{"DATABASE_URL": testDSN, "INVITATION_BASE_URL": "a.test"}, "INVITATION_BASE_URL"},
		{"invitation base not http", map[string]string{"DATABASE_URL": testDSN, "INVITATION_BASE_URL": "ftp://a.test"}, "INVITATION_BASE_URL"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := Load(env(tt.env))
			if err == nil {
				t.Fatal("expected an error")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error %q does not contain %q", err, tt.want)
			}
		})
	}
}

func TestLoadReportsAllProblems(t *testing.T) {
	t.Parallel()
	_, err := Load(env(map[string]string{"DB_MAX_CONNS": "1", "LOG_LEVEL": "loud", "CORS_ALLOWED_ORIGINS": "*"}))
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, name := range []string{"DATABASE_URL", "DB_MAX_CONNS", "LOG_LEVEL", "CORS_ALLOWED_ORIGINS"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error %q does not mention %s", err, name)
		}
	}
}

func TestLoadInvalidTrustedProxyDoesNotStop(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		value string
	}{
		{"hostname", "localhost"},
		{"cidr", "172.28.0.0/16"},
		{"out of range octet", "172.28.0.300"},
		{"host and port", "172.28.0.10:80"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cfg, err := Load(env(map[string]string{"DATABASE_URL": testDSN, "TRUSTED_PROXY_ADDR": tt.value}))
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if cfg.TrustedProxy.IsValid() {
				t.Fatalf("TrustedProxy = %v, want none", cfg.TrustedProxy)
			}
		})
	}
}

func TestParseTrustedProxyLogsWarning(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		value    string
		want     netip.Addr
		wantWarn bool
	}{
		{"unset trusts none silently", "", netip.Addr{}, false},
		{"valid is silent", "172.28.0.10", netip.MustParseAddr("172.28.0.10"), false},
		{"invalid warns and trusts none", "not-an-ip", netip.Addr{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var buf bytes.Buffer
			logger := slog.New(slog.NewTextHandler(&buf, nil))
			if got := parseTrustedProxy(tt.value, logger); got != tt.want {
				t.Fatalf("parseTrustedProxy = %v, want %v", got, tt.want)
			}
			hasWarn := strings.Contains(buf.String(), "level=WARN") && strings.Contains(buf.String(), "TRUSTED_PROXY_ADDR")
			if hasWarn != tt.wantWarn {
				t.Fatalf("warning logged = %v, want %v; log: %q", hasWarn, tt.wantWarn, buf.String())
			}
		})
	}
}

func TestLoadNeverEchoesDatabaseURL(t *testing.T) {
	t.Parallel()
	const secret = "s3cr3t-sentinel"
	dsn := "postgres://halufka:" + secret + "@localhost/halufka"
	_, err := Load(env(map[string]string{"DATABASE_URL": dsn, "DB_MAX_CONNS": "1", "DB_MIN_CONNS": "x", "LOG_LEVEL": "loud"}))
	if err == nil {
		t.Fatal("expected an error")
	}
	if strings.Contains(err.Error(), secret) || strings.Contains(err.Error(), dsn) {
		t.Fatalf("error leaks the DSN: %v", err)
	}
}
