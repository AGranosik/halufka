package adminscript

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"
	"time"
)

// fakeTerminal stands in for the operating system terminal.
type fakeTerminal struct {
	secret   string
	readErr  error
	saveErr  error
	block    chan struct{} // when set, readPassword waits for it
	started  chan struct{} // closed when readPassword begins
	restored int
}

func (f *fakeTerminal) readPassword() ([]byte, error) {
	if f.started != nil {
		close(f.started)
	}
	if f.block != nil {
		<-f.block
	}
	return []byte(f.secret), f.readErr
}

func (f *fakeTerminal) save() (func() error, error) {
	if f.saveErr != nil {
		return nil, f.saveErr
	}
	return func() error { f.restored++; return nil }, nil
}

func TestConsoleReadsPipedLines(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{"unix line ends", "Anna\nSmith\n", []string{"Anna", "Smith"}},
		{"windows line ends", "Anna\r\nSmith\r\n", []string{"Anna", "Smith"}},
		{"no line end on the last line", "Anna\nSmith", []string{"Anna", "Smith"}},
		{"spaces are kept", "  Anna \n\tSmith\t\n", []string{"  Anna ", "\tSmith\t"}},
		{"empty line is an empty value", "\nSmith\n", []string{"", "Smith"}},
		{"byte order mark at the start only", "\ufeffAnna\n\ufeffSmith\n", []string{"Anna", "\ufeffSmith"}},
		{"accents", "José\nNúñez\n", []string{"José", "Núñez"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c := NewConsole(strings.NewReader(tt.input), io.Discard)
			for i, ask := range []func(context.Context, string) (string, error){c.Ask, c.AskSecret} {
				got, err := ask(context.Background(), "x: ")
				if err != nil {
					t.Fatalf("value %d: %v", i, err)
				}
				if got != tt.want[i] {
					t.Errorf("value %d = %q, want %q", i, got, tt.want[i])
				}
			}
		})
	}
}

// The console must not read past the line it returns: a later hidden read on a
// terminal takes its input from the same file.
func TestConsoleDoesNotReadAhead(t *testing.T) {
	t.Parallel()
	in := strings.NewReader("first\nsecond\n")
	c := NewConsole(in, io.Discard)

	if _, err := c.Ask(context.Background(), "x: "); err != nil {
		t.Fatalf("Ask: %v", err)
	}
	rest, err := io.ReadAll(in)
	if err != nil || string(rest) != "second\n" {
		t.Fatalf("left in the input = %q, %v; want %q", rest, err, "second\n")
	}
}

func TestConsolePipedOutput(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	c := NewConsole(strings.NewReader("boss_01\nSup3r-secret-pass\n"), &out)

	if _, err := c.Ask(context.Background(), "Login: "); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), "Login: \n"; got != want {
		t.Errorf("output after Ask = %q, want %q", got, want)
	}
	out.Reset()
	if _, err := c.AskSecret(context.Background(), "Password: "); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.Contains(got, "not hidden") || !strings.HasSuffix(got, "Password: \n") {
		t.Errorf("output after AskSecret = %q, want a not-hidden warning, the label and a new line", got)
	}
	if strings.Contains(got, "Sup3r-secret-pass") {
		t.Errorf("output contains the password: %q", got)
	}
}

func TestConsoleInputErrors(t *testing.T) {
	t.Parallel()
	errBoom := errors.New("boom")
	tests := []struct {
		name string
		in   io.Reader
		want error
	}{
		{"no input", strings.NewReader(""), errInputEnded},
		{"line too long", strings.NewReader(strings.Repeat("a", maxLineBytes+1) + "\n"), errLineTooLong},
		{"read fails", iotest.ErrReader(errBoom), errBoom},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c := NewConsole(tt.in, io.Discard)
			got, err := c.Ask(context.Background(), "x: ")
			if !errors.Is(err, tt.want) || got != "" {
				t.Fatalf("got %q, %v; want \"\", %v", got, err, tt.want)
			}
		})
	}
}

func TestConsoleAcceptsALineOfTheMaximumLength(t *testing.T) {
	t.Parallel()
	line := strings.Repeat("a", maxLineBytes)
	c := NewConsole(strings.NewReader(line+"\n"), io.Discard)
	got, err := c.Ask(context.Background(), "x: ")
	if err != nil || got != line {
		t.Fatalf("got %d bytes, %v", len(got), err)
	}
}

// A failed read ends the prompt line, so the error is not printed after the label.
func TestConsoleEndsThePromptLineWhenAReadFails(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		console func(out io.Writer) *Console
	}{
		{"piped", func(out io.Writer) *Console { return NewConsole(strings.NewReader(""), out) }},
		{"terminal", func(out io.Writer) *Console {
			return &Console{in: strings.NewReader(""), out: out, tty: &fakeTerminal{readErr: io.EOF}}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var out bytes.Buffer
			if _, err := tt.console(&out).AskSecret(context.Background(), "Password: "); err == nil {
				t.Fatal("expected an error")
			}
			if !strings.HasSuffix(out.String(), "Password: \n") {
				t.Errorf("output = %q, want the label and a line end", out.String())
			}
		})
	}
}

type failingWriter struct{ err error }

func (w failingWriter) Write([]byte) (int, error) { return 0, w.err }

func TestConsoleReportsAPromptItCannotWrite(t *testing.T) {
	t.Parallel()
	errBoom := errors.New("boom")
	c := NewConsole(strings.NewReader("value\n"), failingWriter{errBoom})

	if _, err := c.Ask(context.Background(), "x: "); !errors.Is(err, errBoom) {
		t.Errorf("Ask error = %v, want boom", err)
	}
	if _, err := c.AskSecret(context.Background(), "x: "); !errors.Is(err, errBoom) {
		t.Errorf("AskSecret error = %v, want boom", err)
	}
}

// A file that is not a terminal, as with "admin create < answers.txt", is read
// like a pipe.
func TestConsoleReadsARegularFile(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "answers.txt")
	if err := os.WriteFile(path, []byte("from-a-file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(filepath.Clean(path))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	got, err := NewConsole(f, io.Discard).AskSecret(context.Background(), "x: ")
	if err != nil || got != "from-a-file" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestConsoleHidesSecretsOnATerminal(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	tty := &fakeTerminal{secret: "Sup3r-secret-pass"}
	in := strings.NewReader("boss_01\n")
	c := &Console{in: in, out: &out, tty: tty}

	login, err := c.Ask(context.Background(), "Login: ")
	if err != nil || login != "boss_01" {
		t.Fatalf("Ask = %q, %v", login, err)
	}
	// The terminal echoes the line break of a visible value itself.
	if got, want := out.String(), "Login: "; got != want {
		t.Errorf("output after Ask = %q, want %q", got, want)
	}
	out.Reset()

	secret, err := c.AskSecret(context.Background(), "Password: ")
	if err != nil || secret != "Sup3r-secret-pass" {
		t.Fatalf("AskSecret = %q, %v", secret, err)
	}
	if got, want := out.String(), "Password: \n"; got != want {
		t.Errorf("output after AskSecret = %q, want %q", got, want)
	}
}

func TestConsoleTerminalErrors(t *testing.T) {
	t.Parallel()
	errBoom := errors.New("boom")
	tests := []struct {
		name string
		tty  *fakeTerminal
		want error
	}{
		{"mode cannot be read", &fakeTerminal{saveErr: errBoom}, errBoom},
		{"read fails", &fakeTerminal{readErr: errBoom}, errBoom},
		{"end of input", &fakeTerminal{readErr: io.EOF}, errInputEnded},
		{"line too long", &fakeTerminal{secret: strings.Repeat("a", maxLineBytes+1)}, errLineTooLong},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c := &Console{in: strings.NewReader(""), out: io.Discard, tty: tt.tty}
			got, err := c.AskSecret(context.Background(), "x: ")
			if !errors.Is(err, tt.want) || got != "" {
				t.Fatalf("got %q, %v; want \"\", %v", got, err, tt.want)
			}
		})
	}
}

// Ctrl+C cancels the context while a read is blocked. The read must give up.
func TestConsoleStopsWaitingWhenCancelled(t *testing.T) {
	t.Parallel()

	t.Run("visible value", func(t *testing.T) {
		t.Parallel()
		r, w := io.Pipe()
		t.Cleanup(func() { _ = w.Close() })
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()

		_, err := NewConsole(r, io.Discard).Ask(ctx, "x: ")
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("error = %v, want DeadlineExceeded", err)
		}
	})

	t.Run("hidden value restores the terminal", func(t *testing.T) {
		t.Parallel()
		tty := &fakeTerminal{block: make(chan struct{}), started: make(chan struct{})}
		t.Cleanup(func() { close(tty.block) })
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		go func() {
			<-tty.started
			cancel()
		}()
		c := &Console{in: strings.NewReader(""), out: io.Discard, tty: tty}

		_, err := c.AskSecret(ctx, "x: ")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("error = %v, want Canceled", err)
		}
		if tty.restored != 1 {
			t.Errorf("terminal restored %d times, want 1", tty.restored)
		}
	})

	t.Run("already cancelled reads nothing", func(t *testing.T) {
		t.Parallel()
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		in := strings.NewReader("value\n")

		_, err := NewConsole(in, io.Discard).Ask(ctx, "x: ")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("error = %v, want Canceled", err)
		}
		if in.Len() != len("value\n") {
			t.Error("input was consumed")
		}
	})
}
