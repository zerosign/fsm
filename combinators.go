package fsm

import (
	"context"
	"iter"

	"golang.org/x/sync/errgroup"
)

func Guard[From, Event, To, System any](
	f func(From, Event) error,
	next Transition[From, Event, To, System],
) Transition[From, Event, To, System] {
	return func(ctx context.Context, s From, e Event) (Outcome[To, System], error) {
		if err := f(s, e); err != nil {
			return Outcome[To, System]{}, Reject(s, e, err)
		}

		return next(ctx, s, e)
	}
}

func Sequence[System any](
	ctx context.Context,
	sys System,
	effects ...Effect[System],
) error {

	for _, f := range effects {
		if err := f(ctx, sys); err != nil {
			return err
		}
	}

	return nil
}

func Parallize[System any](
	ctx context.Context,
	sys System,
	effects ...Effect[System],
) error {
	group, ctx := errgroup.WithContext(ctx)

	for _, f := range effects {
		group.Go(func() error {
			return f(ctx, sys)
		})
	}

	return group.Wait()
}

func Fold[State, Event any](
	ctx context.Context, 
	initial State, 
	events iter.Seq[Event],
	step func(context.Context, State, Event) (State, error),
) iter.Seq2[State, error] {
	return func(yield func(State, error) bool) {
		curr := initial 

		for ev := range events {
			next, err := step(ctx, curr, ev)
			if err != nil {
				yield(curr, err)
				return
			}

			curr = next 
			if !yield(curr, nil) {
				return
			}
		}
	}
}
