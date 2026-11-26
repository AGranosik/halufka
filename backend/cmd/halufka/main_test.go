package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// A command line the program does not accept exits 2 and shows the usage,
// before any configuration or database is needed.
func TestRunUsageErrors(t *testing.T) {
	t.Parallel()
	tests := map[string][]string{
		"no command":              nil,
		"unknown command":         {"backup"},
		"admin without a mode":    {"admin"},
		"admin with unknown mode": {"admin", "delete"},
		"admin with extra args":   {"admin", "create", "now"},
		"migrate without a mode":  {"migrate"},
	}
	for name, args := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var stdout, stderr bytes.Buffer

			code := run(context.Background(), args, strings.NewReader(""), &stdout, &stderr)

			if code != 2 {
				t.Errorf("exit code = %d, want 2", code)
			}
			if !strings.Contains(stderr.String(), "admin create|reset") {
				t.Errorf("stderr = %q, want the usage line", stderr.String())
			}
			if stdout.Len() != 0 {
				t.Errorf("stdout = %q, want nothing", stdout.String())
			}
		})
	}
}
