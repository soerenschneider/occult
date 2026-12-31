package main

import (
	"fmt"
	"log/slog"
	"os"
	"os/user"
	"path/filepath"
	"strings"

	"github.com/hashicorp/vault/api"
	"github.com/hashicorp/vault/api/auth/approle"
	"github.com/soerenschneider/occult/v2/internal"
	"github.com/soerenschneider/occult/v2/internal/config"
	"github.com/soerenschneider/occult/v2/internal/vault"
	auth "github.com/soerenschneider/occult/v2/internal/vault/auth"
)

// openTerminal opens the terminal used to prompt for secrets in emergency mode. It's a variable to allow replacing it
// in tests.
var openTerminal = func() (internal.Terminal, error) {
	return internal.OpenTTY()
}

type dependencies struct {
	vaultAuth api.AuthMethod
	vault     internal.Vault
	terminal  internal.Terminal

	source internal.SecretSource
	occult *internal.Occult
}

func buildDeps(conf config.OccultConfig, emergency bool) *dependencies {
	deps := &dependencies{}
	err := deps.buildSecretSource(conf, emergency)
	dieOnError(err, "could not build secret source")

	deps.occult, err = internal.NewOccult(deps.source, conf)
	dieOnError(err, "could not build occult")

	return deps
}

func (d *dependencies) buildSecretSource(conf config.OccultConfig, emergency bool) error {
	var err error
	if emergency {
		// never build the vault client in emergency mode, so vault is not accessed under any circumstances.
		// The terminal is deliberately never closed: after an abandoned read (e.g. Ctrl-C at a prompt) closing it
		// blocks on some platforms until the read returns. It's closed by the OS when occult exits.
		d.terminal, err = openTerminal()
		if err != nil {
			return err
		}
		d.source, err = internal.NewPromptSecretSource(d.terminal, conf.UnlockRequests)
		return err
	}

	if err = d.buildVaultAuth(conf); err != nil {
		return fmt.Errorf("can not build vault auth: %w", err)
	}

	if err = d.buildVaultClient(conf); err != nil {
		return fmt.Errorf("can not build vault client: %w", err)
	}

	d.source, err = internal.NewVaultSecretSource(d.vault)
	return err
}

func dieOnError(err error, msg string) {
	if err != nil {
		slog.Error(msg, "error", err)
		os.Exit(1)
	}
}

func (d *dependencies) buildVaultAuth(conf config.OccultConfig) error {
	var err error
	switch conf.VaultAuth.Type {
	case config.VaultAuthApprole:
		secretId := &approle.SecretID{
			FromFile:   expandPath(conf.VaultAuth.ApproleSecretFile),
			FromString: conf.VaultAuth.ApproleSecret,
		}
		opts := []approle.LoginOption{
			approle.WithMountPath(conf.VaultAuth.ApproleMount),
		}
		d.vaultAuth, err = approle.NewAppRoleAuth(conf.VaultAuth.ApproleRoleId, secretId, opts...)
	default:
		d.vaultAuth = auth.NewTokenImplicitAuth()
	}
	return err
}

func (d *dependencies) buildVaultClient(conf config.OccultConfig) error {
	client, err := getVaultApiClient(conf.VaultAuth)
	if err != nil {
		return err
	}

	var opts []vault.VaultOpt
	if conf.VaultAuth.Type == config.VaultAuthApprole {
		// approle issues a new token on every login, the implicit token must not be revoked
		opts = append(opts, vault.WithRevokeToken())
	}

	d.vault, err = vault.New(client, d.vaultAuth, opts...)
	return err
}

func getVaultApiClient(conf config.VaultConfig) (*api.Client, error) {
	vaultConfig := api.DefaultConfig()
	vaultConfig.MaxRetries = 5
	vaultConfig.Address = conf.Address

	client, err := api.NewClient(vaultConfig)
	if err != nil {
		return nil, err
	}

	return client, nil
}

func expandPath(path string) string {
	if !strings.Contains(path, "~") {
		return path
	}

	usr, err := user.Current()
	if err != nil {
		return path
	}

	dir := usr.HomeDir

	if path == "~" {
		return dir
	} else if strings.HasPrefix(path, "~/") {
		return filepath.Join(dir, path[2:])
	}

	return path
}
