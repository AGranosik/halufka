package adminscript

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

// maxLineBytes is far above the longest valid value (128 code points).
const maxLineBytes = 1024

const byteOrderMark = string(rune(0xFEFF)) // U+FEFF

var (
	errInputEnded  = errors.New("input ended before a value was entered")
	errLineTooLong = errors.New("input line is too long")
)

// terminal is the part of a real terminal that hidden input needs.
type terminal interface {
	// readPassword reads one line without echoing it.
	readPassword() ([]byte, error)
	// save returns a function that puts back the current terminal mode.
	save() (restore func() error, err error)
}

// Console asks on out and reads lines from in. On a terminal, secrets are not
// echoed. Other input (a pipe, a file) is read line by line, so the script can
// be fed by another program. A Console is for one goroutine.
type Console struct {
	in      io.Reader
	out     io.Writer
	tty     terminal // nil when in is not a terminal
	started bool     // the first line has been read
}

var _ Prompter = (*Console)(nil)

// NewConsole returns a Console. Hidden input is used when in is an *os.File
// that is a terminal.
func NewConsole(in io.Reader, out io.Writer) *Console {
	c := &Console{in: in, out: out}
	if f, ok := in.(*os.File); ok && term.IsTerminal(int(f.Fd())) {
		c.tty = fileTerminal{fd: int(f.Fd())}
	}
	return c
}

// Ask shows label and returns the line typed, without its line end. When ctx
// is cancelled it returns ctx.Err(), and the Console must not be used again.
func (c *Console) Ask(ctx context.Context, label string) (string, error) {
	if err := c.write(label); err != nil {
		return "", err
	}
	line, err := await(ctx, c.readLine)
	if err != nil {
		c.endPromptLine()
		return "", err
	}
	if c.tty == nil {
		// Nothing echoed the line end, so the next output would join the label.
		if err := c.write("\n"); err != nil {
			return "", err
		}
	}
	return line, nil
}

// AskSecret is Ask without echo. Input that is not a terminal cannot be
// hidden by this program, and a warning says so.
func (c *Console) AskSecret(ctx context.Context, label string) (string, error) {
	if c.tty == nil {
		if err := c.write("(input is not a terminal: it is not hidden if you type it)\n"); err != nil {
			return "", err
		}
		return c.Ask(ctx, label)
	}

	if err := c.write(label); err != nil {
		return "", err
	}
	restore, err := c.tty.save()
	if err != nil {
		return "", fmt.Errorf("reading the terminal mode: %w", err)
	}
	line, err := await(ctx, c.readHidden)
	if ctx.Err() != nil {
		// The read is still blocked with echo off; put the terminal back.
		restoreErr := restore()
		c.endPromptLine()
		return "", errors.Join(ctx.Err(), restoreErr)
	}
	if err != nil {
		c.endPromptLine()
		return "", err
	}
	// The line end was not echoed either.
	if err := c.write("\n"); err != nil {
		return "", err
	}
	return line, nil
}

func (c *Console) write(s string) error {
	if _, err := io.WriteString(c.out, s); err != nil {
		return fmt.Errorf("writing the prompt: %w", err)
	}
	return nil
}

// endPromptLine keeps an error message off the line of the prompt. A failure
// to write is dropped: the caller already has an error to report.
func (c *Console) endPromptLine() {
	_ = c.write("\n")
}

func (c *Console) readHidden() (string, error) {
	line, err := c.tty.readPassword()
	if errors.Is(err, io.EOF) {
		return "", errInputEnded
	}
	if err != nil {
		return "", fmt.Errorf("reading hidden input: %w", err)
	}
	if len(line) > maxLineBytes {
		return "", errLineTooLong
	}
	return string(line), nil
}

// readLine reads up to the next line end, one byte at a time: it must not take
// input beyond its own line. A last line without a line end is accepted. A
// byte order mark before the first line, which some Windows shells add to a
// pipe, is dropped.
func (c *Console) readLine() (string, error) {
	var line []byte
	buf := make([]byte, 1)
	for {
		n, err := c.in.Read(buf)
		if n > 0 {
			if buf[0] == '\n' {
				break
			}
			line = append(line, buf[0])
			// Room for a byte order mark and the '\r' of a Windows line end.
			if len(line) > maxLineBytes+len(byteOrderMark)+1 {
				return "", errLineTooLong
			}
		}
		if errors.Is(err, io.EOF) {
			if len(line) == 0 {
				return "", errInputEnded
			}
			break
		}
		if err != nil {
			return "", fmt.Errorf("reading input: %w", err)
		}
	}

	s := strings.TrimSuffix(string(line), "\r")
	if !c.started {
		s = strings.TrimPrefix(s, byteOrderMark)
		c.started = true
	}
	if len(s) > maxLineBytes {
		return "", errLineTooLong
	}
	return s, nil
}

// await runs read and returns its result, or ctx.Err() when ctx is cancelled
// first. A blocked read of standard input cannot be interrupted: after a
// cancel its goroutine stays until the read returns or the process exits,
// which for this one-shot command is at once.
func await(ctx context.Context, read func() (string, error)) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	type result struct {
		line string
		err  error
	}
	done := make(chan result, 1) // buffered: an abandoned read never blocks
	go func() {
		line, err := read()
		done <- result{line, err}
	}()
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case r := <-done:
		return r.line, r.err
	}
}

// fileTerminal is the terminal behind a file descriptor.
type fileTerminal struct{ fd int }

func (t fileTerminal) readPassword() ([]byte, error) { return term.ReadPassword(t.fd) }

func (t fileTerminal) save() (func() error, error) {
	state, err := term.GetState(t.fd)
	if err != nil {
		return nil, err
	}
	return func() error { return term.Restore(t.fd, state) }, nil
}
