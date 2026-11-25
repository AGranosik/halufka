// Command gatecheck is quality gate 4: it runs the unit and integration
// tests with coverage and fails on any failed or skipped test, on a failed
// build, or on a total coverage below 80%. Run it from the repo root with
//
//	go -C backend run ./tools/gatecheck
//
// TEST_DATABASE_URL must be set (a missing variable fails; it never skips).
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

const (
	minTotal    = 80.0
	profileFile = "coverage.out"
	// testPackageParallelism caps how many test packages `go test` runs at
	// once (-p). Each integration package opens its own PostgreSQL connections;
	// running them all together exhausts the database's max_connections (100).
	testPackageParallelism = "2"
)

func main() {
	os.Exit(run(context.Background(), os.Getenv, execRunner{}, os.Stdout, os.Stderr))
}

// event is one line of `go test -json` output (test2json plus the
// build-output/build-fail events go1.24+ emits for compile errors).
type event struct {
	Action      string
	Package     string
	Test        string
	Output      string
	ImportPath  string
	FailedBuild string
}

// summary is what the event stream says.
type summary struct {
	passed, skipped int
	problems        []string
}

// summarize reads a `go test -json` stream. It prints one PASS line per
// passed top-level test and the captured output of everything that failed.
// A package-level skip is ignored (a package without tests is not a skipped
// test); a package-level pass counts for nothing.
func summarize(r io.Reader, out io.Writer) (summary, error) {
	var (
		s        summary
		testOut  = map[string]*strings.Builder{}
		buildOut = map[string]*strings.Builder{}
	)
	appendTo := func(m map[string]*strings.Builder, key, text string) {
		b, ok := m[key]
		if !ok {
			b = &strings.Builder{}
			m[key] = b
		}
		b.WriteString(text)
	}
	printed := func(m map[string]*strings.Builder, key string) {
		if b, ok := m[key]; ok {
			_, _ = io.WriteString(out, b.String())
		}
	}

	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var ev event
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			s.problems = append(s.problems, fmt.Sprintf("unparsable test output line: %q", line))
			continue
		}
		key := ev.Package + "\x00" + ev.Test
		switch ev.Action {
		case "build-output":
			appendTo(buildOut, ev.ImportPath, ev.Output)
		case "output":
			appendTo(testOut, key, ev.Output)
		case "pass":
			if ev.Test == "" {
				continue
			}
			s.passed++
			if !strings.Contains(ev.Test, "/") {
				_, _ = fmt.Fprintf(out, "PASS %s %s\n", ev.Package, ev.Test)
			}
		case "skip":
			if ev.Test == "" {
				continue
			}
			s.skipped++
			s.problems = append(s.problems, fmt.Sprintf("SKIPPED %s %s", ev.Package, ev.Test))
		case "fail":
			if ev.Test != "" {
				s.problems = append(s.problems, fmt.Sprintf("FAILED %s %s", ev.Package, ev.Test))
				printed(testOut, key)
				continue
			}
			s.problems = append(s.problems, fmt.Sprintf("FAILED package %s", ev.Package))
			if ev.FailedBuild != "" {
				printed(buildOut, ev.FailedBuild)
			} else {
				printed(testOut, key)
			}
		}
	}
	if err := sc.Err(); err != nil {
		return s, fmt.Errorf("reading test output: %w", err)
	}
	return s, nil
}

// parseTotal extracts the percentage from the `total:` line of
// `go tool cover -func`.
func parseTotal(funcOutput string) (float64, error) {
	for _, line := range strings.Split(funcOutput, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "total:") {
			continue
		}
		fields := strings.Fields(line)
		last := fields[len(fields)-1]
		if !strings.HasSuffix(last, "%") {
			return 0, fmt.Errorf("malformed total line %q", line)
		}
		v, err := strconv.ParseFloat(strings.TrimSuffix(last, "%"), 64)
		if err != nil {
			return 0, fmt.Errorf("malformed total line %q: %w", line, err)
		}
		return v, nil
	}
	return 0, errors.New("no total: line in go tool cover output")
}

// verdict lists the reasons the gate fails; empty means pass.
func verdict(s summary, total float64) []string {
	reasons := append([]string(nil), s.problems...)
	if s.passed == 0 {
		reasons = append(reasons, "no test passed")
	}
	if total < minTotal {
		reasons = append(reasons, fmt.Sprintf("total coverage %.1f%% is below %.1f%%", total, minTotal))
	}
	return reasons
}

// runner abstracts the two external commands so run can be tested.
type runner interface {
	// goTest runs the tests, writing the JSON stream to stdout.
	goTest(ctx context.Context, stdout, stderr io.Writer) error
	// coverFunc returns the output of `go tool cover -func`.
	coverFunc(ctx context.Context) (string, error)
}

type execRunner struct{}

// goTestCmd is the `go test` run the gate performs.
func goTestCmd(ctx context.Context) *exec.Cmd {
	return exec.CommandContext(ctx, "go",
		"test", "-tags=integration", "-count=1", "-covermode=atomic",
		"-coverpkg=./internal/...", "-coverprofile="+profileFile, "-json",
		"-p="+testPackageParallelism, "./internal/...",
	)
}

func (execRunner) goTest(ctx context.Context, stdout, stderr io.Writer) error {
	cmd := goTestCmd(ctx)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	return cmd.Run()
}

func (execRunner) coverFunc(ctx context.Context) (string, error) {
	var buf bytes.Buffer
	cmd := exec.CommandContext(ctx, "go", "tool", "cover", "-func="+profileFile)
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	if err := cmd.Run(); err != nil {
		return buf.String(), err
	}
	return buf.String(), nil
}

// run is the gate. It returns the process exit code: 0 pass, 1 fail.
func run(ctx context.Context, getenv func(string) string, r runner, out, errw io.Writer) int {
	fail := func(format string, a ...any) int {
		_, _ = fmt.Fprintf(errw, "gatecheck: FAIL: "+format+"\n", a...)
		return 1
	}

	if getenv("TEST_DATABASE_URL") == "" {
		return fail("TEST_DATABASE_URL is not set (the integration tests need a Postgres with CREATEDB rights)")
	}
	// A stale profile must never satisfy go tool cover.
	if err := os.Remove(profileFile); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fail("removing stale %s: %v", profileFile, err)
	}

	var events bytes.Buffer
	testErr := r.goTest(ctx, &events, errw)
	s, err := summarize(&events, out)
	if err != nil {
		return fail("%v", err)
	}
	if testErr != nil || len(s.problems) > 0 {
		for _, p := range s.problems {
			_, _ = fmt.Fprintln(errw, "gatecheck:", p)
		}
		if testErr != nil {
			return fail("go test failed: %v", testErr)
		}
		return fail("%d problem(s) in the test run", len(s.problems))
	}

	coverOut, err := r.coverFunc(ctx)
	if err != nil {
		return fail("go tool cover failed: %v\n%s", err, coverOut)
	}
	total, err := parseTotal(coverOut)
	if err != nil {
		return fail("%v", err)
	}

	_, _ = fmt.Fprintf(out, "gatecheck: %d tests passed, %d skipped, total coverage %.1f%% (minimum %.1f%%)\n",
		s.passed, s.skipped, total, minTotal)
	if reasons := verdict(s, total); len(reasons) > 0 {
		return fail("%s", strings.Join(reasons, "; "))
	}
	_, _ = fmt.Fprintln(out, "gatecheck: PASS")
	return 0
}
