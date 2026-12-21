package fsm_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zerosign/fsm"
)

type done struct{}
type finish struct{}
type fail struct{}

func (done) isTestState()   {}
func (finish) isTestEvent() {}
func (fail) isTestEvent()   {}

func TestSpecGraphInspection(t *testing.T) {
	sp := fsm.NewSpec[testState, testEvent, *testSys](nil)
	var _ fsm.Graph = sp

	fsm.Register(sp, func(_ context.Context, _ idle, ev start) (fsm.Outcome[active, *testSys], error) {
		return fsm.Pure[active, *testSys](active{Level: ev.Level}), nil
	})
	fsm.Register(sp, func(_ context.Context, _ active, _ stop) (fsm.Outcome[idle, *testSys], error) {
		return fsm.Noop[idle, *testSys](idle{}), nil
	})
	// Polymorphic target transition with explicit concrete targets.
	fsm.Register(
		sp,
		func(_ context.Context, _ active, _ finish) (fsm.Outcome[testState, *testSys], error) {
			return fsm.Noop[testState, *testSys](done{}), nil
		},
		reflect.TypeFor[done](),
		reflect.TypeFor[idle](),
	)

	// Unreachable orphan state branch (never reachable from idle).
	type orphan struct{}
	fsm.Register(sp, func(_ context.Context, o orphan, _ fail) (fsm.Outcome[orphan, *testSys], error) {
		return fsm.Noop[orphan, *testSys](o), nil
	})

	edges := sp.Edges()
	assertTrue(t, len(edges) == 5, "expected 5 edges, got %d: %+v", len(edges), edges)

	// Mutating returned Edges slice must not mutate Spec's internal slice.
	edges[0].From = nil
	assertTrue(t, sp.Edges()[0].From == reflect.TypeFor[idle](), "Edges() did not return an independent copy")

	reachable := sp.Reachable(reflect.TypeFor[idle]())
	wantReachable := []reflect.Type{
		reflect.TypeFor[idle](),
		reflect.TypeFor[active](),
		reflect.TypeFor[done](),
	}
	assertTrue(t, slices.Equal(reachable, wantReachable), "got reachable %v, want %v", reachable, wantReachable)
	assertTrue(t, !slices.Contains(reachable, reflect.TypeFor[orphan]()), "orphan should not be reachable from idle")

	terminals := sp.Terminals()
	wantTerminals := []reflect.Type{reflect.TypeFor[done]()}
	assertTrue(t, slices.Equal(terminals, wantTerminals), "got terminals %v, want %v", terminals, wantTerminals)

	mermaid := sp.Mermaid()
	wantMermaid := "stateDiagram-v2\n" +
		"    idle --> active : start\n" +
		"    active --> idle : stop\n" +
		"    active --> done : finish\n" +
		"    active --> idle : finish\n" +
		"    orphan --> orphan : fail\n"
	assertTrue(t, mermaid == wantMermaid, "unexpected Mermaid output:\ngot:\n%s\nwant:\n%s", mermaid, wantMermaid)

	var out strings.Builder
	visitor := fsm.NewMermaidVisitor(&out)
	assertTrue(t, sp.Accept(visitor) == nil, "unexpected Accept error")
	assertTrue(t, out.String() == wantMermaid, "unexpected visitor output:\ngot:\n%s\nwant:\n%s", out.String(), wantMermaid)
	assertTrue(t, visitor.String() == "", "expected empty internal buffer when Out is set")

	// Runtime Flow registered via Spec still executes transitions normally.
	runner := fsm.NewRunner(&testSys{})
	st, err := sp.Flow.Step(t.Context(), runner, idle{}, start{Level: 3})
	assertTrue(t, err == nil && st == (active{Level: 3}), "expected active{3}, got %#v (err=%v)", st, err)
}

type failingVisitor struct {
	failAt string
	err    error
}

func (v failingVisitor) Begin(fsm.Graph) error {
	if v.failAt == "begin" {
		return v.err
	}
	return nil
}

func (v failingVisitor) VisitEdge(fsm.Edge) error {
	if v.failAt == "edge" {
		return v.err
	}
	return nil
}

func (v failingVisitor) End() error {
	if v.failAt == "end" {
		return v.err
	}
	return nil
}

func TestAcceptErrors(t *testing.T) {
	sp := fsm.NewSpec[testState, testEvent, *testSys](nil)
	fsm.Register(sp, func(_ context.Context, _ idle, ev start) (fsm.Outcome[active, *testSys], error) {
		return fsm.Pure[active, *testSys](active{Level: ev.Level}), nil
	})

	sentinel := errors.New("stop")
	for _, stage := range []string{"begin", "edge", "end"} {
		t.Run(stage, func(t *testing.T) {
			err := fsm.Accept(sp, failingVisitor{failAt: stage, err: sentinel})
			assertTrue(t, errors.Is(err, sentinel), "expected sentinel error at %s, got %v", stage, err)
		})
	}
}
