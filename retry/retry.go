package retry

import (
	"context"
	"time"
)

type ExecFunc func(ctx context.Context) error
type IsRetryableFunc func(err error) bool

type Options struct {
	MaxRetries  int
	IsRetryable IsRetryableFunc
}

type Option func(*Options)

func MaxRetries(maxRetries int) Option {
	return func(opts *Options) {
		opts.MaxRetries = maxRetries
	}
}

func IsRetryable(isRetryable IsRetryableFunc) Option {
	return func(opts *Options) {
		opts.IsRetryable = isRetryable
	}
}

func Do(ctx context.Context, exec ExecFunc, opts ...Option) error {
	options := &Options{
		MaxRetries: 1,
	}

	for _, opt := range opts {
		opt(options)
	}

	var err error
	backoff := NewBackoff()

	for i := range options.MaxRetries {
		err = exec(ctx)
		if err == nil {
			return nil
		}

		if options.IsRetryable == nil || !options.IsRetryable(err) {
			return err
		}

		duration := backoff.DurationForAttempt(i)

		timer := time.NewTimer(duration)
		select {
		case <-ctx.Done():
			timer.Stop()
			return err
		case <-timer.C:
		}
	}
	return err
}
