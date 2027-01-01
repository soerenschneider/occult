package internal

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/soerenschneider/occult/v2/internal/config"
)

// Terminal is an interactive terminal the operator uses to enter secrets.
type Terminal interface {
	io.Writer
	// ReadPassword reads a line without echoing it. It returns early with the context's error if ctx is done.
	ReadPassword(ctx context.Context) ([]byte, error)
	// ReadLine reads a line, echoing it. It returns early with the context's error if ctx is done.
	ReadLine(ctx context.Context) (string, error)
}

// PromptSecretSource asks the operator for each secret interactively instead of reading it from Vault. Entering an
// empty secret skips the profile.
type PromptSecretSource struct {
	term      Terminal
	positions map[string]int
	total     int
}

func NewPromptSecretSource(term Terminal, requests []config.UnlockConfig) (*PromptSecretSource, error) {
	if term == nil {
		return nil, errors.New("empty terminal")
	}

	positions := make(map[string]int, len(requests))
	for i, req := range requests {
		if _, found := positions[req.Profile]; !found {
			positions[req.Profile] = i + 1
		}
	}

	return &PromptSecretSource{
		term:      term,
		positions: positions,
		total:     len(requests),
	}, nil
}

func (p *PromptSecretSource) GetSecret(ctx context.Context, req config.UnlockConfig) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	p.printf("\n[%d/%d] Profile %q → %s\n", p.positions[req.Profile], p.total, req.Profile, commandName(req.Command))
	p.printf("Passphrase (empty to skip): ")
	secret, err := p.term.ReadPassword(ctx)
	// the newline typed by the operator is not echoed
	p.printf("\n")
	if err != nil {
		return nil, err
	}

	if len(secret) == 0 {
		p.printf("Skipping profile %q\n", req.Profile)
		return nil, ErrSkipped
	}

	return secret, nil
}

func (p *PromptSecretSource) ConfirmRetry(ctx context.Context, req config.UnlockConfig, cause error) (bool, error) {
	p.printf("Unlocking profile %q failed: %v\n", req.Profile, cause)
	for {
		p.printf("Retry? [Y/n]: ")
		answer, err := p.term.ReadLine(ctx)
		if err != nil {
			p.printf("\n")
			return false, err
		}

		switch strings.ToLower(strings.TrimSpace(answer)) {
		case "", "y", "yes":
			return true, nil
		case "n", "no":
			return false, nil
		}
	}
}

func (p *PromptSecretSource) printf(format string, args ...any) {
	// nothing sensible can be done if writing to the terminal fails, reading the answer will fail as well
	_, _ = fmt.Fprintf(p.term, format, args...)
}

func commandName(command string) string {
	name, _, _ := strings.Cut(command, " ")
	return name
}
