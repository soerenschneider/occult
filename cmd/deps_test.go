package main

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/soerenschneider/occult/v2/internal"
	"github.com/soerenschneider/occult/v2/internal/config"
)

type nopTerminal struct {
	bytes.Buffer
}

func (n *nopTerminal) ReadPassword(context.Context) ([]byte, error) { return nil, nil }
func (n *nopTerminal) ReadLine(context.Context) (string, error)     { return "", nil }

func TestBuildSecretSource_EmergencyDoesNotBuildVault(t *testing.T) {
	orig := openTerminal
	t.Cleanup(func() { openTerminal = orig })
	openTerminal = func() (internal.Terminal, error) { return &nopTerminal{}, nil }

	conf := config.OccultConfig{
		VaultAuth:      config.VaultConfig{Address: "https://vault.invalid:8200", Type: config.VaultAuthApprole},
		UnlockRequests: []config.UnlockConfig{{Profile: "a", Command: "true"}},
	}

	deps := &dependencies{}
	if err := deps.buildSecretSource(conf, true); err != nil {
		t.Fatal(err)
	}

	if deps.vault != nil || deps.vaultAuth != nil {
		t.Error("vault must not be built in emergency mode")
	}
	if _, ok := deps.source.(*internal.PromptSecretSource); !ok {
		t.Errorf("expected prompt secret source, got %T", deps.source)
	}
}

func TestBuildSecretSource_EmergencyWithoutTerminal(t *testing.T) {
	orig := openTerminal
	t.Cleanup(func() { openTerminal = orig })
	openTerminal = func() (internal.Terminal, error) { return nil, internal.ErrNoTerminal }

	deps := &dependencies{}
	if err := deps.buildSecretSource(config.OccultConfig{}, true); !errors.Is(err, internal.ErrNoTerminal) {
		t.Fatalf("expected ErrNoTerminal, got %v", err)
	}
}

func TestBuildSecretSource_Vault(t *testing.T) {
	conf := config.OccultConfig{
		VaultAuth: config.VaultConfig{Address: "https://vault.invalid:8200", Type: config.VaultAuthImplicit},
	}

	deps := &dependencies{}
	if err := deps.buildSecretSource(conf, false); err != nil {
		t.Fatal(err)
	}
	if _, ok := deps.source.(*internal.VaultSecretSource); !ok {
		t.Errorf("expected vault secret source, got %T", deps.source)
	}
}
