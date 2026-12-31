package internal

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/soerenschneider/occult/v2/internal/config"
)

// fakeTerminal answers reads from pre-defined queues. If a queue is exhausted, reads block until ctx is done.
type fakeTerminal struct {
	passwords []string
	lines     []string
	out       bytes.Buffer
}

func (f *fakeTerminal) Write(p []byte) (int, error) {
	return f.out.Write(p)
}

func (f *fakeTerminal) ReadPassword(ctx context.Context) ([]byte, error) {
	if len(f.passwords) == 0 {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	pw := f.passwords[0]
	f.passwords = f.passwords[1:]
	return []byte(pw), nil
}

func (f *fakeTerminal) ReadLine(ctx context.Context) (string, error) {
	if len(f.lines) == 0 {
		<-ctx.Done()
		return "", ctx.Err()
	}
	line := f.lines[0]
	f.lines = f.lines[1:]
	return line, nil
}

var promptRequests = []config.UnlockConfig{
	{Profile: "disk", Command: "cryptsetup open /dev/sdb1 data --key-file=-"},
	{Profile: "ssh", Command: "ssh-add -"},
}

func newTestPromptSource(t *testing.T, term Terminal) *PromptSecretSource {
	t.Helper()
	source, err := NewPromptSecretSource(term, promptRequests)
	if err != nil {
		t.Fatal(err)
	}
	return source
}

func TestNewPromptSecretSource_NilTerminal(t *testing.T) {
	if _, err := NewPromptSecretSource(nil, promptRequests); err == nil {
		t.Fatal("expected error")
	}
}

func TestPromptSecretSource_GetSecret(t *testing.T) {
	term := &fakeTerminal{passwords: []string{"hunter2 with spaces "}}
	source := newTestPromptSource(t, term)

	secret, err := source.GetSecret(context.Background(), promptRequests[1])
	if err != nil {
		t.Fatal(err)
	}
	if string(secret) != "hunter2 with spaces " {
		t.Errorf("secret must be returned verbatim, got %q", secret)
	}

	out := term.out.String()
	if !strings.Contains(out, `[2/2] Profile "ssh" → ssh-add`) {
		t.Errorf("missing profile header in output: %q", out)
	}
	if strings.Contains(out, "hunter2") {
		t.Errorf("secret must not be written to the terminal: %q", out)
	}
}

func TestPromptSecretSource_GetSecret_EmptySkips(t *testing.T) {
	term := &fakeTerminal{passwords: []string{""}}
	source := newTestPromptSource(t, term)

	_, err := source.GetSecret(context.Background(), promptRequests[0])
	if !errors.Is(err, ErrSkipped) {
		t.Fatalf("expected ErrSkipped, got %v", err)
	}
}

func TestPromptSecretSource_GetSecret_Cancelled(t *testing.T) {
	term := &fakeTerminal{}
	source := newTestPromptSource(t, term)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := source.GetSecret(ctx, promptRequests[0])
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if term.out.Len() != 0 {
		t.Errorf("must not prompt when already cancelled, got %q", term.out.String())
	}
}

func TestPromptSecretSource_GetSecret_ReadError(t *testing.T) {
	source := newTestPromptSource(t, &errTerminal{})
	if _, err := source.GetSecret(context.Background(), promptRequests[0]); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("expected read error, got %v", err)
	}
}

func TestPromptSecretSource_ConfirmRetry(t *testing.T) {
	tests := []struct {
		name  string
		lines []string
		want  bool
	}{
		{name: "default", lines: []string{""}, want: true},
		{name: "yes", lines: []string{"Y"}, want: true},
		{name: "yes with whitespace", lines: []string{" yes \r"}, want: true},
		{name: "no", lines: []string{"n"}, want: false},
		{name: "invalid then no", lines: []string{"maybe", "no"}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			term := &fakeTerminal{lines: tt.lines}
			source := newTestPromptSource(t, term)

			got, err := source.ConfirmRetry(context.Background(), promptRequests[0], errors.New("bad passphrase"))
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
			if !strings.Contains(term.out.String(), "bad passphrase") {
				t.Errorf("cause must be shown to the operator: %q", term.out.String())
			}
		})
	}
}

func TestPromptSecretSource_ConfirmRetry_Cancelled(t *testing.T) {
	source := newTestPromptSource(t, &fakeTerminal{})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := source.ConfirmRetry(ctx, promptRequests[0], errors.New("x")); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

type errTerminal struct {
	bytes.Buffer
}

func (e *errTerminal) ReadPassword(context.Context) ([]byte, error) {
	return nil, io.ErrUnexpectedEOF
}

func (e *errTerminal) ReadLine(context.Context) (string, error) {
	return "", io.ErrUnexpectedEOF
}
