package light

import (
	"context"
	"errors"
	"log/slog"
	"reflect"
	"slices"
	"testing"

	. "github.com/zerosign/fsm"
)

func testStep(
	ctx context.Context,
	r *Runner[LightSwitch],
	state LightState,
	event LightEvent,
) (LightState, error) {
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
}

func TestSampleSwitch(t *testing.T) {
	runner := NewRunner(LightSwitch{
		Log: func(ctx context.Context, msg string) error {
			slog.Default().InfoContext(ctx, msg)
			return nil
		},
	})

	stateOn, err := runner.Apply(
		t.Context(),
		Off{},
		ToggleOn{Scale: 10},
		TurnOn,
	)
	if err != nil {
		t.Error(err)
	}

	stateOff, err := runner.Apply(
		t.Context(),
		stateOn,
		ToggleOff{},
		TurnOff,
	)
	if err != nil {
		t.Error(err)
	}

	_ = stateOff
}

func TestLightSpecAndFlow(t *testing.T) {
	sp := NewLightSpec()

	wantEdges := []Edge{
		{From: reflect.TypeFor[Off](), Event: reflect.TypeFor[ToggleOn](), To: reflect.TypeFor[On]()},
		{From: reflect.TypeFor[On](), Event: reflect.TypeFor[ToggleOff](), To: reflect.TypeFor[Off]()},
	}

	if got := sp.Edges(); !slices.Equal(got, wantEdges) {
		t.Fatalf("got edges %+v, want %+v", got, wantEdges)
	}

	wantReachable := []reflect.Type{reflect.TypeFor[Off](), reflect.TypeFor[On]()}
	if got := sp.Reachable(reflect.TypeFor[Off]()); !slices.Equal(got, wantReachable) {
		t.Fatalf("got reachable %v, want %v", got, wantReachable)
	}
	if terminals := sp.Terminals(); len(terminals) != 0 {
		t.Fatalf("expected cyclic switch with 0 terminals, got %v", terminals)
	}

	wantMermaid := "stateDiagram-v2\n" +
		"    Off --> On : ToggleOn\n" +
		"    On --> Off : ToggleOff\n"
	if got := sp.Mermaid(); got != wantMermaid {
		t.Fatalf("got mermaid:\n%s\nwant:\n%s", got, wantMermaid)
	}
	t.Logf("\n%s", sp.Mermaid())

	runner := NewRunner(LightSwitch{})

	st, err := sp.Flow.Step(t.Context(), runner, Off{}, ToggleOn{Scale: 50})
	if err != nil || st != (On{Scale: 50}) {
		t.Fatalf("expected On{50}, got %#v (err=%v)", st, err)
	}

	st, err = sp.Flow.Step(t.Context(), runner, st, ToggleOff{})

	if err != nil || st != (Off{}) {
		t.Fatalf("expected Off{}, got %#v (err=%v)", st, err)
	}

	if _, err := sp.Flow.Step(t.Context(), runner, Off{}, ToggleOn{Scale: 0}); !errors.Is(err, Rejected) {
		t.Fatalf("expected Rejected for Scale=0, got %v", err)
	}

	if _, err := sp.Flow.Step(t.Context(), runner, Off{}, ToggleOff{}); !errors.Is(err, Invalid) {
		t.Fatalf("expected Invalid for Off+ToggleOff, got %v", err)
	}
}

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

func BenchmarkLightFlow(b *testing.B) {
	b.ReportAllocs()

	flow := NewLightSpec().Flow
	runner := NewRunner(LightSwitch{
		Log: func(ctx context.Context, msg string) error {
			slog.Default().InfoContext(ctx, msg)
			return nil
		},
	})

	for b.Loop() {

		stateOn, err := flow.Step(b.Context(), runner, Off{}, ToggleOn{Scale: 10})

		if err != nil || errors.Is(err, Invalid) {
			b.Error(err)
		}

		stateOff, err := flow.Step(b.Context(), runner, stateOn, ToggleOff{})

		if err != nil || errors.Is(err, Invalid) {
			b.Error(err)
		}

		_ = stateOff
	}
}
