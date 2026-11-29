package fsm

import (
	"context"
	"time"
)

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
	attempts int, backoff time.Duration,
	f Effect[System],
) Effect[System] {
	return func(ctx context.Context, sys System) error {
		var err error

		for attempt := range attempts - 1 {
			if err = f(ctx, sys); err == nil {
				return nil
			}
		
			if attempt == attempts || ctx.Err() != nil {
				break
			}
			
			select {
		
			case <- ctx.Done():
				return ctx.Err()

			case <- time.After(backoff * time.Duration(attempt)):
				// continue
			}
		}

		return err
	}
}
