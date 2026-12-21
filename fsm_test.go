package fsm_test

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zerosign/fsm"
)

type testState interface {
	isTestState()
}

type testEvent interface {
	isTestEvent()
}

type idle struct{}
type active struct{ Level int }

func (idle) isTestState()   {}
func (active) isTestState() {}

type start struct{ Level int }
type stop struct{}

func (start) isTestEvent() {}
func (stop) isTestEvent()  {}

type testSys struct {
	log []string
}

func appendLog(msg string) fsm.Effect[*testSys] {
	return func(_ context.Context, sys *testSys) error {
		sys.log = append(sys.log, msg)
		return nil
	}
}

func failWith(err error) fsm.Effect[*testSys] {
	return func(context.Context, *testSys) error {
		return err
	}
}

func positiveLevel(reason error) func(idle, start) error {
	return func(_ idle, ev start) error {
		if ev.Level <= 0 {
			return reason
		}
		return nil
	}
}

func assertTrue(t *testing.T, ok bool, format string, args ...any) {
	t.Helper()
	if !ok {
		t.Fatalf(format, args...)
	}
}

func assertIf(t *testing.T, when, ok bool, format string, args ...any) {
	t.Helper()
	if when && !ok {
		t.Fatalf(format, args...)
	}
}

func TestRunnerApply(t *testing.T) {
	rejectReason := errors.New("must be positive")
	effectCause := errors.New("db unavailable")

	cases := []struct {
		name      string
		event     start
		tx        fsm.Transition[idle, start, active, *testSys]
		wantState active
		wantErr   error
		wantLog   []string
		checkErr  func(t *testing.T, err error)
	}{
		{
			name:  "success runs all effects in order",
			event: start{Level: 7},
			tx: func(_ context.Context, _ idle, ev start) (fsm.Outcome[active, *testSys], error) {
				return fsm.Pure(active{Level: ev.Level}, appendLog("a"), appendLog("b")), nil
			},
			wantState: active{Level: 7},
			wantLog:   []string{"a", "b"},
		},
		{
			name:  "guard rejection skips effects and wraps RejectionError",
			event: start{Level: -1},
			tx: fsm.Guard(
				positiveLevel(rejectReason),
				func(_ context.Context, _ idle, ev start) (fsm.Outcome[active, *testSys], error) {
					return fsm.Pure(active{Level: ev.Level}, appendLog("should-not-run")), nil
				},
			),
			wantState: active{},
			wantErr:   fsm.Rejected,
			checkErr: func(t *testing.T, err error) {
				t.Helper()
				assertTrue(t, errors.Is(err, rejectReason), "expected rejectReason, got %v", err)
				rej, ok := errors.AsType[*fsm.RejectionError](err)
				assertTrue(t, ok && rej.From == (idle{}) && rej.Event == (start{Level: -1}),
					"unexpected RejectionError: ok=%v err=%+v", ok, rej)
			},
		},
		{
			name:  "effect failure stops remaining effects and wraps EffectError",
			event: start{Level: 42},
			tx: func(_ context.Context, _ idle, ev start) (fsm.Outcome[active, *testSys], error) {
				return fsm.Pure(active{Level: ev.Level}, appendLog("first"), failWith(effectCause), appendLog("third")), nil
			},
			wantState: active{Level: 42},
			wantErr:   fsm.Failed,
			wantLog:   []string{"first"},
			checkErr: func(t *testing.T, err error) {
				t.Helper()
				assertTrue(t, errors.Is(err, effectCause), "expected effectCause, got %v", err)
				effErr, ok := errors.AsType[*fsm.EffectError[active]](err)
				assertTrue(t, ok && effErr.Index == 1 && effErr.State.Level == 42 && errors.Is(effErr.Cause, effectCause),
					"unexpected EffectError: ok=%v err=%+v", ok, effErr)
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sys := &testSys{}
			runner := fsm.NewRunner(sys)

			next, err := runner.Apply(t.Context(), idle{}, tc.event, tc.tx)

			assertTrue(t, errors.Is(err, tc.wantErr), "got err=%v, want errors.Is(_, %v)", err, tc.wantErr)
			if tc.checkErr != nil {
				tc.checkErr(t, err)
			}
			assertTrue(t, next == tc.wantState, "got state %+v, want %+v", next, tc.wantState)
			assertTrue(t, slices.Equal(sys.log, tc.wantLog), "got log %v, want %v", sys.log, tc.wantLog)
		})
	}
}

func TestFlowStep(t *testing.T) {
	rejectReason := errors.New("level must be positive")
	effCause := errors.New("write failed")

	startTx := fsm.Guard(
		positiveLevel(rejectReason),
		func(_ context.Context, _ idle, ev start) (fsm.Outcome[active, *testSys], error) {
			if ev.Level == 99 {
				return fsm.Pure(active{Level: 99}, failWith(effCause)), nil
			}
			return fsm.Pure[active, *testSys](active{Level: ev.Level}), nil
		},
	)
	stopTx := func(_ context.Context, _ active, _ stop) (fsm.Outcome[idle, *testSys], error) {
		return fsm.Noop[idle, *testSys](idle{}), nil
	}

	var flow fsm.Flow[testState, testEvent, *testSys]
	fsm.Append(&flow, startTx)
	fsm.Append(&flow, stopTx)

	runner := fsm.NewRunner(&testSys{})

	cases := []struct {
		name      string
		inState   testState
		event     testEvent
		wantState testState
		wantErr   error
		denyErr   error
	}{
		{
			name:      "valid transition",
			inState:   idle{},
			event:     start{Level: 5},
			wantState: active{Level: 5},
		},
		{
			name:      "valid noop transition",
			inState:   active{Level: 5},
			event:     stop{},
			wantState: idle{},
		},
		{
			name:      "rejected transition does not fall through to invalid",
			inState:   idle{},
			event:     start{Level: 0},
			wantState: nil,
			wantErr:   fsm.Rejected,
			denyErr:   fsm.Invalid,
		},
		{
			name:      "effect failure preserves transitioned state",
			inState:   idle{},
			event:     start{Level: 99},
			wantState: active{Level: 99},
			wantErr:   fsm.Failed,
			denyErr:   fsm.Invalid,
		},
		{
			name:      "unmatched pair returns invalid and preserves input state",
			inState:   idle{},
			event:     stop{},
			wantState: idle{},
			wantErr:   fsm.Invalid,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st, err := flow.Step(t.Context(), runner, tc.inState, tc.event)
			assertTrue(t, errors.Is(err, tc.wantErr), "got err=%v, want errors.Is(_, %v)", err, tc.wantErr)
			assertIf(t, tc.denyErr != nil, !errors.Is(err, tc.denyErr), "did not expect error %v, got %v", tc.denyErr, err)
			assertTrue(t, st == tc.wantState, "got state %#v, want %#v", st, tc.wantState)
		})
	}
}

func TestEffectCombinators(t *testing.T) {
	boom := errors.New("boom")

	cases := []struct {
		name    string
		ctx     func(t *testing.T) context.Context
		effect  func(calls *atomic.Int32) fsm.Effect[*testSys]
		wantErr error
		wantLog []string
		wantN   int32
	}{
		{
			name: "Then runs sequentially and stops on failure",
			effect: func(*atomic.Int32) fsm.Effect[*testSys] {
				return fsm.Then(appendLog("1"), fsm.Then(failWith(boom), appendLog("3")))
			},
			wantErr: boom,
			wantLog: []string{"1"},
		},
		{
			name: "OrElse skips fallback on success",
			effect: func(*atomic.Int32) fsm.Effect[*testSys] {
				return fsm.OrElse(appendLog("primary"), appendLog("alt"))
			},
			wantLog: []string{"primary"},
		},
		{
			name: "OrElse runs fallback on error",
			effect: func(*atomic.Int32) fsm.Effect[*testSys] {
				return fsm.OrElse(failWith(boom), appendLog("alt"))
			},
			wantLog: []string{"alt"},
		},
		{
			name: "OrElse respects cancelled context",
			ctx: func(t *testing.T) context.Context {
				ctx, cancel := context.WithCancel(t.Context())
				cancel()
				return ctx
			},
			effect: func(*atomic.Int32) fsm.Effect[*testSys] {
				return fsm.OrElse(
					func(ctx context.Context, _ *testSys) error { return ctx.Err() },
					appendLog("alt"),
				)
			},
			wantErr: context.Canceled,
		},
		{
			name: "WithTimeout succeeds within deadline",
			effect: func(*atomic.Int32) fsm.Effect[*testSys] {
				return fsm.WithTimeout(50*time.Millisecond, appendLog("fast"))
			},
			wantLog: []string{"fast"},
		},
		{
			name: "WithTimeout expires on slow sleep",
			effect: func(*atomic.Int32) fsm.Effect[*testSys] {
				return fsm.WithTimeout(5*time.Millisecond, fsm.Sleep[*testSys](50*time.Millisecond))
			},
			wantErr: context.DeadlineExceeded,
		},
		{
			name: "WithRetry succeeds on third attempt",
			effect: func(calls *atomic.Int32) fsm.Effect[*testSys] {
				return fsm.WithRetry(3, time.Millisecond, func(_ context.Context, sys *testSys) error {
					if calls.Add(1) < 3 {
						return boom
					}
					sys.log = append(sys.log, "ok")
					return nil
				})
			},
			wantLog: []string{"ok"},
			wantN:   3,
		},
		{
			name: "WithRetry returns error when attempts exhausted",
			effect: func(calls *atomic.Int32) fsm.Effect[*testSys] {
				return fsm.WithRetry(2, time.Millisecond, func(context.Context, *testSys) error {
					calls.Add(1)
					return boom
				})
			},
			wantErr: boom,
			wantN:   2,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			if tc.ctx != nil {
				ctx = tc.ctx(t)
			}

			var calls atomic.Int32
			sys := &testSys{}
			err := tc.effect(&calls)(ctx, sys)

			assertTrue(t, errors.Is(err, tc.wantErr), "got err=%v, want errors.Is(_, %v)", err, tc.wantErr)
			assertTrue(t, slices.Equal(sys.log, tc.wantLog), "got log %v, want %v", sys.log, tc.wantLog)
			assertIf(t, tc.wantN != 0, calls.Load() == tc.wantN, "got calls=%d, want %d", calls.Load(), tc.wantN)
		})
	}
}

func TestSequenceAndParallize(t *testing.T) {
	boom := errors.New("boom")

	cases := []struct {
		name    string
		run     func(ctx context.Context, sys *testSys, count *atomic.Int32) error
		wantErr error
		wantLog []string
		wantN   int32
	}{
		{
			name: "Sequence stops on first error",
			run: func(ctx context.Context, sys *testSys, _ *atomic.Int32) error {
				return fsm.Sequence(ctx, sys, appendLog("s1"), failWith(boom), appendLog("s3"))
			},
			wantErr: boom,
			wantLog: []string{"s1"},
		},
		{
			name: "Parallize runs all effects",
			run: func(ctx context.Context, sys *testSys, count *atomic.Int32) error {
				return fsm.Parallize(ctx, sys,
					func(context.Context, *testSys) error { count.Add(1); return nil },
					func(context.Context, *testSys) error { count.Add(1); return nil },
				)
			},
			wantN: 2,
		},
		{
			name: "Parallize cancels sibling on error",
			run: func(ctx context.Context, sys *testSys, _ *atomic.Int32) error {
				return fsm.Parallize(ctx, sys,
					func(context.Context, *testSys) error { return boom },
					func(ctx context.Context, _ *testSys) error {
						<-ctx.Done()
						return ctx.Err()
					},
				)
			},
			wantErr: boom,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sys := &testSys{}
			var count atomic.Int32
			err := tc.run(t.Context(), sys, &count)

			assertTrue(t, errors.Is(err, tc.wantErr), "got err=%v, want errors.Is(_, %v)", err, tc.wantErr)
			assertTrue(t, slices.Equal(sys.log, tc.wantLog), "got log %v, want %v", sys.log, tc.wantLog)
			assertIf(t, tc.wantN != 0, count.Load() == tc.wantN, "got count=%d, want %d", count.Load(), tc.wantN)
		})
	}
}

func TestFold(t *testing.T) {
	negErr := errors.New("negative")
	step := func(_ context.Context, acc, ev int) (int, error) {
		if ev < 0 {
			return acc, negErr
		}
		return acc + ev, nil
	}

	cases := []struct {
		name       string
		initial    int
		events     []int
		stopAfter  int
		wantStates []int
		wantErr    error
	}{
		{
			name:       "yields all intermediate states",
			initial:    0,
			events:     []int{1, 2, 3},
			wantStates: []int{1, 3, 6},
		},
		{
			name:       "stops on step error yielding last state",
			initial:    10,
			events:     []int{5, -1, 100},
			wantStates: []int{15, 15},
			wantErr:    negErr,
		},
		{
			name:       "stops cleanly on early break",
			initial:    0,
			events:     []int{1, 2, 3, 4},
			stopAfter:  2,
			wantStates: []int{1, 3},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var states []int
			var gotErr error
			for v, err := range fsm.Fold(t.Context(), tc.initial, slices.Values(tc.events), step) {
				states = append(states, v)
				if err != nil || (tc.stopAfter > 0 && len(states) == tc.stopAfter) {
					gotErr = err
					break
				}
			}

			assertTrue(t, errors.Is(gotErr, tc.wantErr), "got err=%v, want errors.Is(_, %v)", gotErr, tc.wantErr)
			assertTrue(t, slices.Equal(states, tc.wantStates), "got states %v, want %v", states, tc.wantStates)
		})
	}
}
