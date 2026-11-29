package fsm

import "context"

// Effect declare effectful function that consume a system and progress state
type Effect[System any] func(ctx context.Context, system System) error

// Outcome the result wrapper for next transition of state paired with zero or
// more effect.
type Outcome[State, System any] struct {
	State  State
	Fs []Effect[System]
}

// Transition directed edge of state machine modeled as pure function.
type Transition[From, Event, To, System any] func(
	ctx context.Context, 
	state From,
	event Event,
) (Outcome[To, System], error)

// Pure construct a an Outcome from target state and one or more effects
func Pure[State, System any](
	next State, 
	effects ...Effect[System],
) Outcome[State, System] {
	return Outcome[State, System]{
		State: next, 
		Fs: effects,
	}
}

// Noop returns the current state unchanged with zero side effects.
func Noop[State, System any](current State) Outcome[State, System] {
	return Outcome[State, System]{
		State: current,
	}
}


