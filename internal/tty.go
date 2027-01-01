package internal

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"golang.org/x/term"
)

const ttyPath = "/dev/tty"

var ErrNoTerminal = errors.New("emergency mode requires an interactive terminal")

// TTY is the controlling terminal of the process. It is used instead of stdin and stderr so prompts work even if
// those are redirected, and are not mixed up with log output.
type TTY struct {
	file *os.File
	fd   int
}

func OpenTTY() (*TTY, error) {
	file, err := os.OpenFile(ttyPath, os.O_RDWR, 0)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNoTerminal, err)
	}

	fd := int(file.Fd()) // #nosec: G115 file descriptors fit into an int
	if !term.IsTerminal(fd) {
		_ = file.Close()
		return nil, ErrNoTerminal
	}

	return &TTY{file: file, fd: fd}, nil
}

func (t *TTY) Write(p []byte) (int, error) {
	return t.file.Write(p)
}

// Close closes the terminal. Do not call it while a read might still be pending, as it blocks until the read returns
// on some platforms.
func (t *TTY) Close() error {
	return t.file.Close()
}

func (t *TTY) ReadPassword(ctx context.Context) ([]byte, error) {
	state, err := term.GetState(t.fd)
	if err != nil {
		return nil, err
	}

	restore := func() {
		// ReadPassword disables echo, turn it back on if it gets abandoned
		_ = term.Restore(t.fd, state)
	}
	return readCancelable(ctx, func() ([]byte, error) { return term.ReadPassword(t.fd) }, restore)
}

func (t *TTY) ReadLine(ctx context.Context) (string, error) {
	line, err := readCancelable(ctx, t.readLine, nil)
	return string(line), err
}

// readLine reads byte by byte so nothing beyond the line gets buffered and lost for subsequent reads.
func (t *TTY) readLine() ([]byte, error) {
	var line []byte
	buf := make([]byte, 1)
	for {
		n, err := t.file.Read(buf)
		if n > 0 {
			if buf[0] == '\n' {
				return line, nil
			}
			line = append(line, buf[0])
		}
		if err != nil {
			if errors.Is(err, io.EOF) && len(line) > 0 {
				return line, nil
			}
			return line, err
		}
	}
}

// readCancelable runs the blocking read in the background and returns early if ctx is done, calling onCancel if not
// nil. Reads from a terminal can not be interrupted, so an abandoned read keeps blocking in the background. This is
// fine as the context is only cancelled when occult shuts down.
func readCancelable(ctx context.Context, read func() ([]byte, error), onCancel func()) ([]byte, error) {
	type result struct {
		data []byte
		err  error
	}

	results := make(chan result, 1)
	go func() {
		data, err := read()
		results <- result{data: data, err: err}
	}()

	select {
	case res := <-results:
		return res.data, res.err
	case <-ctx.Done():
		if onCancel != nil {
			onCancel()
		}
		return nil, ctx.Err()
	}
}
