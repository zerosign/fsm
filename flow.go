package fsm

import "context"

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
			var zero S
			return zero, false, nil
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

	for _, match := range f.rules {
		if next, ok, err := match(ctx, r, state, event); ok {
			return next, err
		}
	}

	return state, Invalid
}
