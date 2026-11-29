package lswitch

import "context"

import . "github.com/zerosign/fsm"

// states
type Off struct{}
type On struct {
	Scale int
}

// events / actions
type ToggleOn struct{ Scale int }
type ToggleOff struct{}

// systems/envs
type LightSwitch struct {
	Log func(context.Context, string) error
}
//
// var LightSwitchFlow = func() *Flow[State, Event, System] {
// 	return nil
// }()

func TurnOn(ctx context.Context, state Off, event ToggleOn) (Outcome[On, LightSwitch], error) {

	if event.Scale <= 0 || event.Scale > 100 {
		return Outcome[On, LightSwitch]{}, Reject(state, event, InvalidBrightness)
	}

	next := On{Scale: event.Scale}

	logEff := func(ctx context.Context, system LightSwitch) error {
		// return system.Log(ctx, fmt.Sprintf("light turn on at %d%%", next.Scale))
		return nil
	}

	return Pure(next, logEff), nil
}

func TurnOff(ctx context.Context, state On, event ToggleOff) (Outcome[Off, LightSwitch], error) {

	logEff := func(ctx context.Context, system LightSwitch) error {
		// return system.Log(ctx, fmt.Sprintf("light turned off (was %d%%)", state.Scale))
		return nil
	}

	return Pure(Off{}, logEff), nil
}

