package lswitch

import (
	"context"
	"errors"
	// "fmt"
	"log/slog"
	"testing"
	. "github.com/zerosign/fsm"
)

func testStep(
	ctx context.Context,
	r *Runner[LightSwitch],
	state switchState,
	event switchEvent,
) (switchState, error) {

	switch s := state.(type) {
	case Off:
		switch ev := event.(type) {
		case ToggleOn:
			return r.Apply(ctx, s, ev, TurnOn)
		}
	case On:
		switch ev := event.(type) {
		case ToggleOff:
			return r.Apply(ctx, s, ev, TurnOff)
		}
	}

	return state, Invalid

	// return state, fmt.Errorf("%w: %T + %T", Invalid, state, event)
}

func TestSampleSwitch(t *testing.T) {

	runner := NewRunner(LightSwitch{
		Log: func(ctx context.Context, msg string) error {
			slog.Default().InfoContext(ctx, msg)
			return nil
		},
	})

	stateOn, err := runner.Apply(t.Context(), Off{}, ToggleOn{Scale: 10}, TurnOn)

	if err != nil {
		t.Error(err)
	}

	stateOff, err := runner.Apply(t.Context(), stateOn, ToggleOff{}, TurnOff)

	if err != nil {
		t.Error(err)
	}

	_ = stateOff
}

type switchState interface{ isSwitchState() }
type switchEvent interface{ isSwitchEvent() }

func (Off) isSwitchState() {}
func (On) isSwitchState()  {}

func (ToggleOn) isSwitchEvent()  {}
func (ToggleOff) isSwitchEvent() {}

func BenchmarkLightSwitch(b *testing.B) {
	b.ReportAllocs()

	runner := NewRunner(LightSwitch{
		Log: func(ctx context.Context, msg string) error {
			slog.Default().InfoContext(ctx, msg)
			return nil
		},
	})

	for b.Loop() {
		stateOn, err := testStep(b.Context(), runner, Off{}, ToggleOn{Scale: 10})

		if err != nil || errors.Is(err, Invalid) {
			b.Error(err)
		}

		stateOff, err := testStep(b.Context(), runner, stateOn, ToggleOff{})

		if err != nil || errors.Is(err, Invalid) {
			b.Error(err)
		}

		_ = stateOff
	}
}
