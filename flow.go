package fsm

import (
	"context"
	"errors"
)

type rule[State, Event, System any] func(
	context.Context,
	*Runner[System],
	State,
	Event,
) (State, bool, error)

type Flow[State, Event, System any] struct {
	rules []rule[State, Event, System]
}

func Append[S, E, From, Event, To, System any](
	f *Flow[S, E, System],
	fn Transition[From, Event, To, System],
) {

	f.rules = append(f.rules, func(
		ctx context.Context,
		r *Runner[System],
		state S, event E,
	) (S, bool, error) {

		s, ok1 := any(state).(From)
		ev, ok2 := any(event).(Event)

		if !ok1 || !ok2 {
			var zero S
			return zero, false, nil
		}

		next, err := r.Apply(
			ctx, s, ev, fn,
		)

		if err != nil {
			if errors.Is(err, Failed) {
				if nextS, ok := any(next).(S); ok {
					return nextS, true, err
				}
			}
			var zero S
			return zero, true, err
		}

		return any(next).(S), true, nil
	})
}

func (f *Flow[State, Event, System]) Step(
	ctx context.Context,
	r *Runner[System],
	state State,
	event Event,
) (State, error) {

	// NOTE: we just use loop in rules in here for matching since the
	// transitions are rarely go beyond 100 transitions, I think normally it can
	// reach out to 20-30 but at that time it should be below 200ns/op overall
	// so having map[_]_ where we should resort onto reflect would not
	// necessarily. Technically, this won't ever be bottleneck of the overall
	// systems.
	//
	for _, match := range f.rules {
		if next, ok, err := match(ctx, r, state, event); ok {
			return next, err
		}
	}

	return state, Invalid
}
