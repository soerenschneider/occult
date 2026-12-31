package internal

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/soerenschneider/occult/v2/internal/config"
)

// scriptedSource returns the given secrets in order and records how often it was called.
type scriptedSource struct {
	secrets []string
	calls   int
}

func (s *scriptedSource) GetSecret(_ context.Context, _ config.UnlockConfig) ([]byte, error) {
	s.calls++
	if len(s.secrets) == 0 {
		return nil, errors.New("no more secrets")
	}
	secret := s.secrets[0]
	s.secrets = s.secrets[1:]
	if secret == "" {
		return nil, ErrSkipped
	}
	return []byte(secret), nil
}

// retryingSource additionally implements RetryPrompter.
type retryingSource struct {
	scriptedSource
	answers []bool
	asked   int
}

func (r *retryingSource) ConfirmRetry(_ context.Context, _ config.UnlockConfig, _ error) (bool, error) {
	r.asked++
	answer := r.answers[0]
	r.answers = r.answers[1:]
	return answer, nil
}

// checkCommand succeeds only if the secret piped to it is "hunter2".
const checkCommand = "grep -qx hunter2"

func runOccult(t *testing.T, source SecretSource, requests ...config.UnlockConfig) error {
	t.Helper()
	conf := config.OccultConfig{UnlockRequests: requests}
	o, err := NewOccult(source, conf)
	if err != nil {
		t.Fatal(err)
	}
	return o.Run(context.Background(), conf, &sync.WaitGroup{})
}

func TestNewOccult_NilSource(t *testing.T) {
	if _, err := NewOccult(nil, config.OccultConfig{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestRun_PipesSecret(t *testing.T) {
	source := &scriptedSource{secrets: []string{"hunter2"}}
	if err := runOccult(t, source, config.UnlockConfig{Profile: "a", Command: checkCommand}); err != nil {
		t.Fatal(err)
	}
}

func TestRun_SkipIsNoError(t *testing.T) {
	source := &scriptedSource{secrets: []string{"", "hunter2"}}
	err := runOccult(t, source,
		config.UnlockConfig{Profile: "skipped", Command: "false"},
		config.UnlockConfig{Profile: "unlocked", Command: checkCommand},
	)
	if err != nil {
		t.Fatal(err)
	}
	if source.calls != 2 {
		t.Errorf("expected both profiles to be processed, got %d calls", source.calls)
	}
}

func TestRun_PreconditionPreventsPrompt(t *testing.T) {
	source := &scriptedSource{}
	absent := true
	req := config.UnlockConfig{
		Profile: "a",
		Command: checkCommand,
		Precondition: &config.PreconditionConfigContainer{
			PreconditionConfig: &config.PathPreconditionConfig{Path: t.TempDir(), WantsAbsence: &absent},
		},
	}
	if err := runOccult(t, source, req); err != nil {
		t.Fatal(err)
	}
	if source.calls != 0 {
		t.Errorf("secret must not be requested if the precondition says no unlock is necessary")
	}
}

func TestRun_NoRetryWithoutRetryPrompter(t *testing.T) {
	source := &scriptedSource{secrets: []string{"wrong", "hunter2"}}
	if err := runOccult(t, source, config.UnlockConfig{Profile: "a", Command: checkCommand}); err == nil {
		t.Fatal("expected error")
	}
	if source.calls != 1 {
		t.Errorf("expected exactly one attempt, got %d", source.calls)
	}
}

func TestRun_RetrySucceeds(t *testing.T) {
	source := &retryingSource{
		scriptedSource: scriptedSource{secrets: []string{"wrong", "hunter2"}},
		answers:        []bool{true},
	}
	if err := runOccult(t, source, config.UnlockConfig{Profile: "a", Command: checkCommand}); err != nil {
		t.Fatal(err)
	}
	if source.calls != 2 || source.asked != 1 {
		t.Errorf("unexpected calls=%d asked=%d", source.calls, source.asked)
	}
}

func TestRun_RetryDeclined(t *testing.T) {
	source := &retryingSource{
		scriptedSource: scriptedSource{secrets: []string{"wrong"}},
		answers:        []bool{false},
	}
	if err := runOccult(t, source, config.UnlockConfig{Profile: "a", Command: checkCommand}); err == nil {
		t.Fatal("expected error")
	}
	if source.calls != 1 {
		t.Errorf("expected one attempt, got %d", source.calls)
	}
}

func TestRun_RetryLimit(t *testing.T) {
	source := &retryingSource{
		scriptedSource: scriptedSource{secrets: []string{"a", "b", "c", "d"}},
		answers:        []bool{true, true, true},
	}
	if err := runOccult(t, source, config.UnlockConfig{Profile: "a", Command: checkCommand}); err == nil {
		t.Fatal("expected error")
	}
	if source.calls != maxUnlockAttempts || source.asked != maxUnlockAttempts-1 {
		t.Errorf("unexpected calls=%d asked=%d", source.calls, source.asked)
	}
}

func TestRun_SkipDuringRetry(t *testing.T) {
	source := &retryingSource{
		scriptedSource: scriptedSource{secrets: []string{"wrong", ""}},
		answers:        []bool{true},
	}
	if err := runOccult(t, source, config.UnlockConfig{Profile: "a", Command: checkCommand}); err != nil {
		t.Fatalf("skipping on retry must not be an error, got %v", err)
	}
}

func TestRun_StopsWhenCancelled(t *testing.T) {
	source := &scriptedSource{secrets: []string{"hunter2", "hunter2"}}
	conf := config.OccultConfig{UnlockRequests: []config.UnlockConfig{
		{Profile: "a", Command: checkCommand},
		{Profile: "b", Command: checkCommand},
	}}
	o, err := NewOccult(source, conf)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := o.Run(ctx, conf, &sync.WaitGroup{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if source.calls != 0 {
		t.Errorf("no secrets must be requested after cancellation, got %d calls", source.calls)
	}
}

// fakeVault implements Vault for testing VaultSecretSource.
type fakeVault struct {
	kv2       map[string]any
	plaintext string
}

func (f *fakeVault) ReadKv2(_ context.Context, _, _ string) (map[string]any, error) {
	return f.kv2, nil
}

func (f *fakeVault) ReadTransitSecret(_ context.Context, _, _, _ string) (string, error) {
	return f.plaintext, nil
}

func TestVaultSecretSource(t *testing.T) {
	source, err := NewVaultSecretSource(&fakeVault{kv2: map[string]any{"pw": "kv2-secret", "num": 1}, plaintext: "transit-secret"})
	if err != nil {
		t.Fatal(err)
	}

	got, err := source.GetSecret(context.Background(), config.UnlockConfig{SecretType: config.Kv2SecretType, Accessor: "pw"})
	if err != nil || string(got) != "kv2-secret" {
		t.Errorf("kv2: got %q, %v", got, err)
	}

	got, err = source.GetSecret(context.Background(), config.UnlockConfig{SecretType: config.TransitSecretType})
	if err != nil || string(got) != "transit-secret" {
		t.Errorf("transit: got %q, %v", got, err)
	}

	if _, err = source.GetSecret(context.Background(), config.UnlockConfig{SecretType: config.Kv2SecretType, Accessor: "missing"}); err == nil {
		t.Error("expected error for missing accessor")
	}

	if _, err = source.GetSecret(context.Background(), config.UnlockConfig{SecretType: config.Kv2SecretType, Accessor: "num"}); err == nil {
		t.Error("expected error for non-string secret")
	}

	if _, err = NewVaultSecretSource(nil); err == nil {
		t.Error("expected error for nil vault")
	}
}
