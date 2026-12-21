package fsm

import (
	"context"
	"time"
)

func Sleep[System any](d time.Duration) Effect[System] {
	return func(ctx context.Context, _ System) error {
		t := time.NewTimer(d)

		defer t.Stop()

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
			return nil

		}
	}
}

func Then[System any](f, next Effect[System]) Effect[System] {
	return func(ctx context.Context, sys System) error {
		if err := f(ctx, sys); err != nil {
			return err
		}

		return next(ctx, sys)
	}
}

func OrElse[System any](f, alt Effect[System]) Effect[System] {
	return func(ctx context.Context, sys System) error {

		if err := f(ctx, sys); err == nil {
			return nil
		} else if ctx.Err() != nil {
			return ctx.Err()
		}

		return alt(ctx, sys)
	}
}

func WithTimeout[System any](
	d time.Duration,
	f Effect[System],
) Effect[System] {
	return func(ctx context.Context, sys System) error {
		newCtx, cancel := context.WithTimeout(ctx, d)
		defer cancel()
		return f(newCtx, sys)
	}
}

func WithRetry[System any](
	attempts int,
	backoff time.Duration,
	f Effect[System],
) Effect[System] {

	if attempts <= 1 {
		return f
	}

	res := f

	for idx := attempts - 1; idx >= 1; idx-- {
		res = OrElse(f, Then(Sleep[System](backoff*time.Duration(idx)), res))
	}

	return res
}
