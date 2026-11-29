package fsm

import (
	"errors"
	"fmt"
)

var (
	Rejected = errors.New("fsm: transition rejected")
	Invalid  = errors.New("fsm: invalid transition")
	Failed   = errors.New("fsm: effect execution failed")
)

// RejectionError wraps domain level refusal error before any state change
// occurs
type RejectionError struct {
	From   any
	Event  any
	Reason error
}

func (e *RejectionError) Error() string {
	return fmt.Sprintf("fsm: rejected %T on %T: %v", e.Event, e.From, e.Reason)
}

func (e *RejectionError) Unwrap() []error {
	return []error{Rejected, e.Reason}
}

func Reject(from, event any, reason error) error {
	return &RejectionError{From: from, Event: event, Reason: reason}
}

// EffectError preserves
type EffectError[State any] struct {
	State State
	Index int
	Cause error
}

func (e *EffectError[State]) Error() string {
	return fmt.Sprintf("fsm: transition to %T, but effect[%d] failed: %v", e.State, e.Index, e.Cause)
}

func (e *EffectError[State]) Unwrap() []error {
	return []error{Failed, e.Cause}
}
