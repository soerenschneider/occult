package internal

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/soerenschneider/occult/v2/internal/config"
	"github.com/soerenschneider/occult/v2/internal/metrics"
	"github.com/soerenschneider/occult/v2/internal/precondition"
	"go.uber.org/multierr"
)

// define own type as key for context values (SA1029)
type ctxKeys int

const keyProfile ctxKeys = iota

const (
	// stepTimeout limits how long evaluating the precondition, running the unlock command and running the post hooks
	// may take each. Waiting for the operator to enter a secret is deliberately not limited.
	stepTimeout = time.Minute

	// maxUnlockAttempts is the number of times unlocking is tried if the secret source supports retries.
	maxUnlockAttempts = 3
)

type Precondition interface {
	ShouldPerformUnlock(ctx context.Context) bool
}

type Occult struct {
	source SecretSource
	conf   config.OccultConfig
}

func NewOccult(source SecretSource, conf config.OccultConfig) (*Occult, error) {
	if source == nil {
		return nil, errors.New("empty secret source")
	}

	o := &Occult{
		source: source,
		conf:   conf,
	}

	return o, nil
}

func (o *Occult) Run(ctx context.Context, conf config.OccultConfig, wg *sync.WaitGroup) error {
	wg.Add(1)
	defer wg.Done()

	var errs error
	for _, req := range conf.UnlockRequests {
		if err := ctx.Err(); err != nil {
			// do not prompt for or unlock any further profiles when shutting down
			return multierr.Append(errs, err)
		}

		if err := o.processRequest(ctx, req); err != nil {
			errs = multierr.Append(errs, err)
		}
	}

	return errs
}

func (o *Occult) processRequest(ctx context.Context, req config.UnlockConfig) error {
	ctx = context.WithValue(ctx, keyProfile, req.Profile)

	metrics.SetLastInvocation(req.Profile, time.Now())
	metrics.SetUnlocked(req.Profile, false)
	metrics.SetSkipped(req.Profile, false)

	err := o.performUnlockRequest(ctx, req)
	switch {
	case errors.Is(err, ErrSkipped):
		slog.Info("Skipped by operator", "profile", req.Profile)
		metrics.SetSkipped(req.Profile, true)
		return nil
	case err != nil:
		metrics.SetSuccess(req.Profile, false)
		return err
	default:
		metrics.SetSuccess(req.Profile, true)
		return nil
	}
}

func (o *Occult) performUnlockRequest(ctx context.Context, req config.UnlockConfig) error {
	if req.Precondition != nil {
		shouldUnlock, err := evaluatePrecondition(ctx, req)
		if err != nil {
			return err
		}
		if !shouldUnlock {
			slog.Info("Precondition indicates no unlocking necessary", "profile", req.Profile)
			return nil
		}
	}

	if err := o.unlock(ctx, req); err != nil {
		return fmt.Errorf("could not run profile %q: %w", req.Profile, err)
	}
	return nil
}

func evaluatePrecondition(ctx context.Context, req config.UnlockConfig) (bool, error) {
	precondition, err := buildPreconditionImpl(req.Precondition)
	if err != nil {
		return false, fmt.Errorf("could not build precondition for profile %s: %w", req.Profile, err)
	}

	ctx, cancel := context.WithTimeout(ctx, stepTimeout)
	defer cancel()

	slog.Info("Evaluating precondition", "profile", req.Profile)
	return precondition.ShouldPerformUnlock(ctx), nil
}

func buildPreconditionImpl(conf *config.PreconditionConfigContainer) (Precondition, error) {
	switch conf.PreconditionConfig.GetType() {
	case config.PreconditionCmdType:
		cmdConf := conf.PreconditionConfig.(*config.CmdPreconditionConfig)
		return precondition.NewCmd(*cmdConf)
	case config.PreconditionPathType:
		pathConf := conf.PreconditionConfig.(*config.PathPreconditionConfig)
		return precondition.NewPathPrecondition(*pathConf)
	default:
		return nil, errors.New("no precondition to build")
	}
}

func (o *Occult) unlock(ctx context.Context, conf config.UnlockConfig) error {
	if err := o.unlockWithRetries(ctx, conf); err != nil {
		return err
	}
	metrics.SetUnlocked(conf.Profile, true)

	if len(conf.PostHooks) > 0 {
		ctx, cancel := context.WithTimeout(ctx, stepTimeout)
		defer cancel()

		slog.Info("Running post hooks", "profile", conf.Profile, "count", len(conf.PostHooks))
		return runPosthooks(ctx, conf.PostHooks, conf.PostHooksStopOnError)
	}

	return nil
}

// unlockWithRetries gets the secret and pipes it to the unlock command. If the command fails and the secret source
// supports it, the operator is asked whether to retry with a new secret.
func (o *Occult) unlockWithRetries(ctx context.Context, conf config.UnlockConfig) error {
	retrier, canRetry := o.source.(RetryPrompter)

	for attempt := 1; ; attempt++ {
		payload, err := o.source.GetSecret(ctx, conf)
		if err != nil {
			return err
		}

		err = runUnlockCommand(ctx, conf.Command, payload)
		clear(payload)
		if err == nil {
			return nil
		}

		if !canRetry || attempt >= maxUnlockAttempts || ctx.Err() != nil {
			return err
		}

		retry, promptErr := retrier.ConfirmRetry(ctx, conf, err)
		if promptErr != nil {
			return multierr.Append(err, promptErr)
		}
		if !retry {
			return err
		}
	}
}

func runUnlockCommand(ctx context.Context, c string, payload []byte) error {
	ctx, cancel := context.WithTimeout(ctx, stepTimeout)
	defer cancel()

	cmdWithArgs := strings.Split(c, " ")
	slog.Info("Running command", "command", cmdWithArgs[0])

	cmd := exec.CommandContext(ctx, cmdWithArgs[0], cmdWithArgs[1:]...) // #nosec: G204
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	cmd.Stdin = bytes.NewReader(payload)

	if err := cmd.Run(); err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return fmt.Errorf("%s: %w", msg, err)
		}
		return err
	}

	return nil
}

func runPosthooks(ctx context.Context, cmds []string, stopOnError bool) error {
	var errs error

	for _, c := range cmds {
		cmdWithArgs := strings.Split(c, " ")
		slog.Info("Running post hook", "command", c)
		cmd := exec.CommandContext(ctx, cmdWithArgs[0], cmdWithArgs[1:]...) // #nosec: G204
		profile := safeCtxValue(ctx, "UNKNOWN")
		if err := cmd.Run(); err != nil {
			metrics.SetPostHookSuccess(profile, c, false)
			errs = multierr.Append(errs, err)

			if stopOnError {
				return errs
			}
		} else {
			metrics.SetPostHookSuccess(profile, c, true)
		}
	}

	return errs
}

func safeCtxValue(ctx context.Context, def string) string {
	val := ctx.Value(keyProfile)
	if val == nil {
		return def
	}

	valStr, ok := val.(string)
	if ok {
		return valStr
	}

	return def
}
