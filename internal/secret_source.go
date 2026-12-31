package internal

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/soerenschneider/occult/v2/internal/config"
)

// ErrSkipped is returned by a SecretSource when the operator chose to skip unlocking a profile.
var ErrSkipped = errors.New("skipped by operator")

// vaultTimeout limits how long reading a single secret from Vault may take.
const vaultTimeout = time.Minute

// Vault describes all the operations needed to receive the secret data
type Vault interface {
	ReadKv2(ctx context.Context, mount, path string) (map[string]any, error)
	ReadTransitSecret(ctx context.Context, mount, key, ciphertext string) (string, error)
}

// SecretSource returns the secret that is piped to the unlock command of a profile.
type SecretSource interface {
	GetSecret(ctx context.Context, req config.UnlockConfig) ([]byte, error)
}

// RetryPrompter is optionally implemented by a SecretSource that can ask whether a failed unlock should be retried
// with a new secret, e.g. after the operator mistyped a passphrase.
type RetryPrompter interface {
	ConfirmRetry(ctx context.Context, req config.UnlockConfig, cause error) (bool, error)
}

// VaultSecretSource reads secrets from Vault, either from KV2 or by decrypting them using the transit secret engine.
type VaultSecretSource struct {
	vault Vault
}

func NewVaultSecretSource(vault Vault) (*VaultSecretSource, error) {
	if vault == nil {
		return nil, errors.New("empty vault")
	}
	return &VaultSecretSource{vault: vault}, nil
}

func (s *VaultSecretSource) GetSecret(ctx context.Context, req config.UnlockConfig) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, vaultTimeout)
	defer cancel()

	switch req.SecretType {
	case config.Kv2SecretType:
		secret, err := s.vault.ReadKv2(ctx, req.Kv2Mount, req.SecretPath)
		if err != nil {
			return nil, err
		}

		payload, ok := secret[req.Accessor]
		if !ok {
			return nil, fmt.Errorf("%q not found in secret data", req.Accessor)
		}

		payloadStr, ok := payload.(string)
		if !ok {
			return nil, errors.New("can not convert secret to string")
		}
		return []byte(payloadStr), nil
	case config.TransitSecretType:
		plaintext, err := s.vault.ReadTransitSecret(ctx, req.TransitMount, req.TransitKey, req.CipherTextData)
		if err != nil {
			return nil, err
		}
		return []byte(plaintext), nil
	}

	return nil, errors.New("unknown implementation")
}
