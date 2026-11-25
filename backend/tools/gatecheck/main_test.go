package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"
)

func fixture(t *testing.T, name string) string {
	t.Helper()
	b, err := fs.ReadFile(os.DirFS("testdata"), name)
	if err != nil {
		t.Fatalf("reading fixture: %v", err)
	}
	return string(b)
}

func ev(action, pkg, test string) string {
	s := `{"Action":"` + action + `","Package":"` + pkg + `"`
	if test != "" {
		s += `,"Test":"` + test + `"`
	}
	return s + "}\n"
}

func evOut(pkg, test, text string) string {
	return `{"Action":"output","Package":"` + pkg + `","Test":"` + test + `","Output":"` + text + `\n"}` + "\n"
}

func TestSummarize(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name         string
		stream       string
		wantPassed   int
		wantSkipped  int
		wantProblems int
		wantOut      []string
		notOut       []string
	}{
		{
			name:       "all pass, subtests counted but not listed",
			stream:     ev("pass", "p", "TestA/sub") + ev("pass", "p", "TestA") + ev("pass", "p", "TestB") + ev("pass", "p", ""),
			wantPassed: 3,
			wantOut:    []string{"PASS p TestA\n", "PASS p TestB\n"},
			notOut:     []string{"TestA/sub"},
		},
		{
			name:         "a skipped test fails and is named",
			stream:       ev("pass", "p", "TestA") + ev("skip", "p", "TestSlow"),
			wantPassed:   1,
			wantSkipped:  1,
			wantProblems: 1,
		},
		{
			name:       "package level skip is ignored",
			stream:     ev("pass", "p", "TestA") + ev("skip", "q", ""),
			wantPassed: 1,
		},
		{
			name:         "failed test prints its output",
			stream:       evOut("p", "TestBad", "expected 1 got 2") + ev("fail", "p", "TestBad") + ev("fail", "p", ""),
			wantProblems: 2,
			wantOut:      []string{"expected 1 got 2"},
		},
		{
			name:       "package without tests is not a test pass",
			stream:     ev("pass", "p", ""),
			wantPassed: 0,
		},
		{
			name:         "garbage line is a problem",
			stream:       "not json\n" + ev("pass", "p", "TestA"),
			wantPassed:   1,
			wantProblems: 1,
		},
		{
			name:       "blank lines ignored",
			stream:     "\n" + ev("pass", "p", "TestA") + "\n",
			wantPassed: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var out bytes.Buffer
			s, err := summarize(strings.NewReader(tt.stream), &out)
			if err != nil {
				t.Fatalf("summarize: %v", err)
			}
			if s.passed != tt.wantPassed || s.skipped != tt.wantSkipped || len(s.problems) != tt.wantProblems {
				t.Fatalf("got %+v, want passed=%d skipped=%d problems=%d", s, tt.wantPassed, tt.wantSkipped, tt.wantProblems)
			}
			for _, w := range tt.wantOut {
				if !strings.Contains(out.String(), w) {
					t.Errorf("output %q lacks %q", out.String(), w)
				}
			}
			for _, w := range tt.notOut {
				if strings.Contains(out.String(), w) {
					t.Errorf("output %q must not contain %q", out.String(), w)
				}
			}
		})
	}
}

func TestSummarizeSkipNamesTheTest(t *testing.T) {
	t.Parallel()
	s, err := summarize(strings.NewReader(ev("skip", "pkg/x", "TestSlow")), io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.problems) != 1 || !strings.Contains(s.problems[0], "TestSlow") || !strings.Contains(s.problems[0], "pkg/x") {
		t.Fatalf("problems = %v", s.problems)
	}
}

func TestSummarizeRealBuildFailure(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	s, err := summarize(strings.NewReader(fixture(t, "build_fail.jsonl")), &out)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.problems) != 1 || !strings.Contains(s.problems[0], "fx/bad") {
		t.Fatalf("problems = %v", s.problems)
	}
	if !strings.Contains(out.String(), "cannot use") {
		t.Fatalf("compiler message not printed: %q", out.String())
	}
	if s.passed != 0 {
		t.Errorf("passed = %d", s.passed)
	}
}

func TestSummarizeRealNoTestPackage(t *testing.T) {
	t.Parallel()
	s, err := summarize(strings.NewReader(fixture(t, "no_tests.jsonl")), io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if s.passed != 0 || len(s.problems) != 0 {
		t.Fatalf("got %+v, want zero passes and no problems", s)
	}
	if reasons := verdict(s, 100); len(reasons) != 1 || !strings.Contains(reasons[0], "no test passed") {
		t.Fatalf("verdict alone = %v, want only 'no test passed'", reasons)
	}

	both := fixture(t, "no_tests.jsonl") + ev("pass", "fx/good", "TestX")
	s, err = summarize(strings.NewReader(both), io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if s.passed != 1 || len(verdict(s, 100)) != 0 {
		t.Fatalf("alongside a real pass: %+v", s)
	}
}

func TestSummarizeRealSkipAndPass(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	s, err := summarize(strings.NewReader(fixture(t, "skip_and_pass.jsonl")), &out)
	if err != nil {
		t.Fatal(err)
	}
	if s.passed != 2 || s.skipped != 1 || len(s.problems) != 1 || !strings.Contains(s.problems[0], "TestSkipped") {
		t.Fatalf("got %+v", s)
	}
	if !strings.Contains(out.String(), "PASS fx/good TestH\n") || strings.Contains(out.String(), "TestH/sub") {
		t.Fatalf("output = %q", out.String())
	}
}

func TestParseTotal(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		in      string
		want    float64
		wantErr bool
	}{
		{"plain", "a.go:1:\tF\t100.0%\ntotal:\t(statements)\t83.3%\n", 83.3, false},
		{"with CR", "total:\t(statements)\t83.3%\r\n", 83.3, false},
		{"no total", "a.go:1:\tF\t100.0%\n", 0, true},
		{"no percent", "total:\t(statements)\t83.3\n", 0, true},
		{"not a number", "total:\t(statements)\tx%\n", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := parseTotal(tt.in)
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Fatalf("got %v, %v; want %v, err=%v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestVerdictThreshold(t *testing.T) {
	t.Parallel()
	ok := summary{passed: 1}
	if r := verdict(ok, 79.9); len(r) != 1 {
		t.Errorf("79.9 should fail: %v", r)
	}
	if r := verdict(ok, 80.0); len(r) != 0 {
		t.Errorf("80.0 should pass: %v", r)
	}
	if r := verdict(summary{passed: 1, problems: []string{"x"}}, 99); len(r) != 1 {
		t.Errorf("problems must fail: %v", r)
	}
}

func TestGateSettings(t *testing.T) {
	t.Parallel()
	// Integration packages each open Postgres connections; an unbounded -p
	// exhausts max_connections (100). The gate must keep -p=2.
	if args := goTestCmd(context.Background()).Args; !slices.Contains(args, "-p=2") {
		t.Errorf("go test args %v lack -p=2", args)
	}
	if minTotal != 80.0 {
		t.Errorf("minTotal = %v, want 80.0", minTotal)
	}
}

type fakeRunner struct {
	events   string
	testErr  error
	coverOut string
	coverErr error
	coverRan bool
	profile  bool // whether coverage.out existed when goTest ran
}

func (f *fakeRunner) goTest(_ context.Context, stdout, _ io.Writer) error {
	_, err := os.Stat(profileFile)
	f.profile = err == nil
	_, _ = io.WriteString(stdout, f.events)
	return f.testErr
}

func (f *fakeRunner) coverFunc(context.Context) (string, error) {
	f.coverRan = true
	return f.coverOut, f.coverErr
}

const goodCover = "x.go:1:\tF\t100.0%\ntotal:\t(statements)\t91.2%\n"

func envWith(url string) func(string) string {
	return func(k string) string {
		if k == "TEST_DATABASE_URL" {
			return url
		}
		return ""
	}
}

func TestRun(t *testing.T) {
	passes := ev("pass", "p", "TestMigrationBaseline") + ev("pass", "p", "TestHealthOK")
	tests := []struct {
		name     string
		env      string
		fake     fakeRunner
		wantCode int
		wantOut  string
		wantErr  string
		wantCov  bool
	}{
		{
			name:     "pass",
			env:      "x",
			fake:     fakeRunner{events: passes, coverOut: goodCover},
			wantCode: 0,
			wantOut:  "PASS p TestMigrationBaseline",
			wantCov:  true,
		},
		{
			name:     "missing env names the variable",
			env:      "",
			fake:     fakeRunner{events: passes, coverOut: goodCover},
			wantCode: 1,
			wantErr:  "TEST_DATABASE_URL",
		},
		{
			name:     "skipped test fails",
			env:      "x",
			fake:     fakeRunner{events: passes + ev("skip", "p", "TestSlow"), coverOut: goodCover},
			wantCode: 1,
			wantErr:  "SKIPPED p TestSlow",
		},
		{
			name:     "failed test prints output",
			env:      "x",
			fake:     fakeRunner{events: evOut("p", "TestBad", "boom detail") + ev("fail", "p", "TestBad"), testErr: errors.New("exit status 1")},
			wantCode: 1,
			wantOut:  "boom detail",
			wantErr:  "FAILED p TestBad",
		},
		{
			name:     "go test non-zero with clean-looking stream fails",
			env:      "x",
			fake:     fakeRunner{events: passes, testErr: errors.New("exit status 1"), coverOut: goodCover},
			wantCode: 1,
			wantErr:  "go test failed",
		},
		{
			name:     "real build failure prints compiler message",
			env:      "x",
			fake:     fakeRunner{events: "@build_fail.jsonl", testErr: errors.New("exit status 1"), coverOut: goodCover},
			wantCode: 1,
			wantOut:  "cannot use",
			wantErr:  "FAILED package",
		},
		{
			name:     "go tool cover failing fails",
			env:      "x",
			fake:     fakeRunner{events: passes, coverErr: errors.New("exit status 1"), coverOut: "open coverage.out: no such file"},
			wantCode: 1,
			wantErr:  "go tool cover failed",
			wantCov:  true,
		},
		{
			name:     "coverage below threshold fails",
			env:      "x",
			fake:     fakeRunner{events: passes, coverOut: "total:\t(statements)\t79.9%\n"},
			wantCode: 1,
			wantOut:  "total coverage 79.9%",
			wantErr:  "below 80.0%",
			wantCov:  true,
		},
		{
			name:     "unparsable cover output fails",
			env:      "x",
			fake:     fakeRunner{events: passes, coverOut: "garbage\n"},
			wantCode: 1,
			wantErr:  "no total:",
			wantCov:  true,
		},
		{
			name:     "zero passes fails",
			env:      "x",
			fake:     fakeRunner{events: "@no_tests.jsonl", coverOut: goodCover},
			wantCode: 1,
			wantErr:  "no test passed",
			wantCov:  true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if name, ok := strings.CutPrefix(tt.fake.events, "@"); ok {
				tt.fake.events = fixture(t, name) // read before changing directory
			}
			t.Chdir(t.TempDir()) // run deletes coverage.out relative to the cwd
			var out, errw bytes.Buffer
			code := run(context.Background(), envWith(tt.env), &tt.fake, &out, &errw)
			if code != tt.wantCode {
				t.Fatalf("exit = %d, want %d\nstdout: %s\nstderr: %s", code, tt.wantCode, out.String(), errw.String())
			}
			if !strings.Contains(out.String(), tt.wantOut) {
				t.Errorf("stdout %q lacks %q", out.String(), tt.wantOut)
			}
			if !strings.Contains(errw.String(), tt.wantErr) {
				t.Errorf("stderr %q lacks %q", errw.String(), tt.wantErr)
			}
			if tt.fake.coverRan != tt.wantCov {
				t.Errorf("coverRan = %v, want %v", tt.fake.coverRan, tt.wantCov)
			}
		})
	}
}

func TestRunRemovesStaleProfile(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile(profileFile, []byte("mode: atomic\nstale\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	f := &fakeRunner{events: ev("pass", "p", "TestA"), coverOut: goodCover}
	var out, errw bytes.Buffer
	if code := run(context.Background(), envWith("x"), f, &out, &errw); code != 0 {
		t.Fatalf("exit = %d: %s", code, errw.String())
	}
	if f.profile {
		t.Error("stale coverage.out was still present when go test started")
	}
}

func TestRunRemovesStaleProfileOnFailure(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile(profileFile, []byte("stale"), 0o600); err != nil {
		t.Fatal(err)
	}
	f := &fakeRunner{testErr: errors.New("exit status 1")}
	var out, errw bytes.Buffer
	if code := run(context.Background(), envWith("x"), f, &out, &errw); code != 1 {
		t.Fatalf("exit = %d", code)
	}
	if _, err := os.Stat(profileFile); err == nil {
		t.Error("stale coverage.out survived a failed run")
	}
}
