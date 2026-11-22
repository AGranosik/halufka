package config

import (
	"log/slog"
	"reflect"
	"strings"
	"testing"
)

const testDSN = "postgres://halufka@localhost/halufka"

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
			want: Config{DatabaseURL: testDSN, HTTPAddr: ":8080", DBMaxConns: 5, DBMinConns: 0, LogLevel: slog.LevelInfo},
		},
		{
			name: "all set",
			env: map[string]string{
				"DATABASE_URL": testDSN, "HTTP_ADDR": "127.0.0.1:9000", "DB_MAX_CONNS": "10", "DB_MIN_CONNS": "2",
				"LOG_LEVEL": "DEBUG", "CORS_ALLOWED_ORIGINS": "http://a.test, https://b.test:8443",
			},
			want: Config{
				DatabaseURL: testDSN, HTTPAddr: "127.0.0.1:9000", DBMaxConns: 10, DBMinConns: 2, LogLevel: slog.LevelDebug,
				CORSAllowedOrigins: []string{"http://a.test", "https://b.test:8443"},
			},
		},
		{
			name: "max conns boundary 2",
			env:  map[string]string{"DATABASE_URL": testDSN, "DB_MAX_CONNS": "2"},
			want: Config{DatabaseURL: testDSN, HTTPAddr: ":8080", DBMaxConns: 2, LogLevel: slog.LevelInfo},
		},
		{
			name: "min equals max",
			env:  map[string]string{"DATABASE_URL": testDSN, "DB_MAX_CONNS": "3", "DB_MIN_CONNS": "3"},
			want: Config{DatabaseURL: testDSN, HTTPAddr: ":8080", DBMaxConns: 3, DBMinConns: 3, LogLevel: slog.LevelInfo},
		},
		{
			name: "duplicates tolerated",
			env:  map[string]string{"DATABASE_URL": testDSN, "CORS_ALLOWED_ORIGINS": "http://a.test,http://a.test"},
			want: Config{
				DatabaseURL: testDSN, HTTPAddr: ":8080", DBMaxConns: 5, LogLevel: slog.LevelInfo,
				CORSAllowedOrigins: []string{"http://a.test", "http://a.test"},
			},
		},
		{
			name: "blank cors is empty",
			env:  map[string]string{"DATABASE_URL": testDSN, "CORS_ALLOWED_ORIGINS": "  "},
			want: Config{DatabaseURL: testDSN, HTTPAddr: ":8080", DBMaxConns: 5, LogLevel: slog.LevelInfo},
		},
		{
			name: "level warn",
			env:  map[string]string{"DATABASE_URL": testDSN, "LOG_LEVEL": "warn"},
			want: Config{DatabaseURL: testDSN, HTTPAddr: ":8080", DBMaxConns: 5, LogLevel: slog.LevelWarn},
		},
		{
			name: "level error",
			env:  map[string]string{"DATABASE_URL": testDSN, "LOG_LEVEL": "error"},
			want: Config{DatabaseURL: testDSN, HTTPAddr: ":8080", DBMaxConns: 5, LogLevel: slog.LevelError},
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

func TestHTTPAddrFromEnv(t *testing.T) {
	t.Parallel()
	if got := HTTPAddrFromEnv(env(nil)); got != ":8080" {
		t.Fatalf("default: got %q", got)
	}
	if got := HTTPAddrFromEnv(env(map[string]string{"HTTP_ADDR": "0.0.0.0:9"})); got != "0.0.0.0:9" {
		t.Fatalf("override: got %q", got)
	}
}
