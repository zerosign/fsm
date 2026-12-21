package fsm

import "context"

type Runner[System any] struct {
	sys System
}

func NewRunner[System any](sys System) *Runner[System]{
	return &Runner[System]{
		sys: sys,
	}
}

func (r *Runner[System]) Apply[From, Event, To any](
	ctx context.Context,
	state From, event Event,
	fn Transition[From, Event, To, System],
) (To, error) {
	var zero To 

	out, err := fn(ctx, state, event) 

	if err != nil {
		return zero, err 
	}

	for idx, fx := range out.Fs {
		if err := fx(ctx, r.sys); err != nil {
			return out.State, &EffectError[To]{
				State: out.State,
				Index: idx,
				Cause: err,
			}
		}
	}

	return out.State, nil
}
