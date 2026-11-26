package app

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

func TestParseAdminArgs(t *testing.T) {
	t.Parallel()
	for _, c := range []AdminCmd{AdminCreate, AdminReset} {
		t.Run(string(c), func(t *testing.T) {
			t.Parallel()
			got, err := ParseAdminArgs([]string{string(c)})
			if err != nil || got != c {
				t.Fatalf("got %q, %v", got, err)
			}
		})
	}
	bad := map[string][]string{
		"empty":      nil,
		"blank":      {""},
		"unknown":    {"delete"},
		"flag form":  {"--reset"},
		"extra args": {"create", "now"},
		"password":   {"reset", "Sup3r-secret-pass"},
	}
	for name, args := range bad {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := ParseAdminArgs(args)
			if !errors.Is(err, ErrUsage) {
				t.Fatalf("err = %v, want ErrUsage", err)
			}
			// A password typed as an argument by mistake must not be echoed.
			if strings.Contains(err.Error(), "Sup3r-secret-pass") {
				t.Fatalf("error repeats an extra argument: %v", err)
			}
		})
	}
}

func TestAdminErrors(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel) // not defer: parallel subtests run after this function returns

	t.Run("unreachable database asks nothing", func(t *testing.T) {
		t.Parallel()
		for _, cmd := range []AdminCmd{AdminCreate, AdminReset} {
			var out bytes.Buffer
			err := Admin(ctx, testConfig(dsn(closedPort(t))), cmd, strings.NewReader(""), &out)
			if err == nil {
				t.Errorf("%s: expected an error", cmd)
			}
			if out.Len() != 0 {
				t.Errorf("%s: output = %q, want no prompt", cmd, out.String())
			}
		}
	})
	t.Run("unknown command", func(t *testing.T) {
		t.Parallel()
		err := Admin(ctx, testConfig(dsn(closedPort(t))), AdminCmd("delete"), strings.NewReader(""), io.Discard)
		if !errors.Is(err, ErrUsage) {
			t.Fatalf("err = %v, want ErrUsage", err)
		}
	})
	t.Run("garbage url", func(t *testing.T) {
		t.Parallel()
		err := Admin(ctx, testConfig("postgres://halufka:"+secret+"@127.0.0.1:notaport/x"), AdminCreate, strings.NewReader(""), io.Discard)
		if err == nil || strings.Contains(err.Error(), secret) {
			t.Fatalf("err = %v", err)
		}
	})
}
