package light

import (
	"context"
	. "github.com/zerosign/fsm"
)

// states
type LightState interface {
	isSwitchState()
}

type Off struct{}

type On struct {
	Scale int
}

func (Off) isSwitchState() {}
func (On) isSwitchState()  {}

// events / actions
type LightEvent interface {
	isSwitchEvent()
}

type ToggleOn struct{ Scale int }
type ToggleOff struct{}

func (ToggleOn) isSwitchEvent()  {}
func (ToggleOff) isSwitchEvent() {}

// systems/envs
type LightSwitch struct {
	Log func(context.Context, string) error
}

// NewLightSpec wires the light switch Flow alongside static transition metadata.
func NewLightSpec() *Spec[LightState, LightEvent, LightSwitch] {
	sp := NewSpec[LightState, LightEvent, LightSwitch](nil)
	Register(sp, TurnOn)
	Register(sp, TurnOff)
	return sp
}

func TurnOn(
	ctx context.Context,
	state Off,
	event ToggleOn,
) (Outcome[On, LightSwitch], error) {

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

func TurnOff(
	ctx context.Context,
	state On,
	event ToggleOff,
) (Outcome[Off, LightSwitch], error) {

	logEff := func(ctx context.Context, system LightSwitch) error {
		// return system.Log(ctx, fmt.Sprintf("light turned off (was %d%%)", state.Scale))
		return nil
	}

	return Pure(Off{}, logEff), nil
}
