package veconst

import "math"

type InverterState uint8

const (
	InverterStateOff                InverterState = 0
	InverterStateLowPower           InverterState = 1
	InverterStateFault              InverterState = 2
	InverterStateBulk               InverterState = 3
	InverterStateAbsorption         InverterState = 4
	InverterStateFloat              InverterState = 5
	InverterStateStorage            InverterState = 6
	InverterStateEqualize           InverterState = 7
	InverterStatePassthru           InverterState = 8
	InverterStateInverting          InverterState = 9
	InverterStatePowerAssist        InverterState = 10
	InverterStatePowerSupply        InverterState = 11
	InverterStateSustain            InverterState = 244
	InverterStateWakeUp             InverterState = 245
	InverterStateRepeatedAbsorption InverterState = 246
	InverterStateAutoEqualize       InverterState = 247
	InverterStateBatterySafe        InverterState = 248
	InverterStateExternalControl    InverterState = 252
	InverterStateUnavailable        InverterState = 255
)

type InverterStateFactoryType struct{}

var InverterStateFactory InverterStateFactoryType

func (InverterStateFactoryType) New(v uint8) InverterState { return InverterState(v) }

func (InverterStateFactoryType) NewEnum(v int) Enum {
	if v < 0 || v > math.MaxUint8 {
		return invalidEnum{v}
	}
	return InverterState(v)
}

func (f InverterStateFactoryType) IntToStringMap() map[int]string { return intToStringMap(f) }

func (InverterStateFactoryType) List() []InverterState {
	return []InverterState{
		InverterStateOff,
		InverterStateLowPower,
		InverterStateFault,
		InverterStateBulk,
		InverterStateAbsorption,
		InverterStateFloat,
		InverterStateStorage,
		InverterStateEqualize,
		InverterStatePassthru,
		InverterStateInverting,
		InverterStatePowerAssist,
		InverterStatePowerSupply,
		InverterStateSustain,
		InverterStateWakeUp,
		InverterStateRepeatedAbsorption,
		InverterStateAutoEqualize,
		InverterStateBatterySafe,
		InverterStateExternalControl,
		InverterStateUnavailable,
	}
}

func (s InverterState) Idx() int {
	return int(s)
}

func (s InverterState) Valid() bool {
	switch s {
	case InverterStateOff,
		InverterStateLowPower,
		InverterStateFault,
		InverterStateBulk,
		InverterStateAbsorption,
		InverterStateFloat,
		InverterStateStorage,
		InverterStateEqualize,
		InverterStatePassthru,
		InverterStateInverting,
		InverterStatePowerAssist,
		InverterStatePowerSupply,
		InverterStateSustain,
		InverterStateWakeUp,
		InverterStateRepeatedAbsorption,
		InverterStateAutoEqualize,
		InverterStateBatterySafe,
		InverterStateExternalControl,
		InverterStateUnavailable:
		return true
	}
	return false
}

func (s InverterState) String() string {
	switch s {
	case InverterStateOff:
		return "Off"
	case InverterStateLowPower:
		return "Low Power"
	case InverterStateFault:
		return "Fault"
	case InverterStateBulk:
		return "Bulk"
	case InverterStateAbsorption:
		return "Absorption"
	case InverterStateFloat:
		return "Float"
	case InverterStateStorage:
		return "Storage"
	case InverterStateEqualize:
		return "Equalize"
	case InverterStatePassthru:
		return "Passthru"
	case InverterStateInverting:
		return "Inverting"
	case InverterStatePowerAssist:
		return "Power assist"
	case InverterStatePowerSupply:
		return "Power supply"
	case InverterStateSustain:
		return "Sustain"
	case InverterStateWakeUp:
		return "Wake-Up"
	case InverterStateRepeatedAbsorption:
		return "Repeated absorption"
	case InverterStateAutoEqualize:
		return "Auto equalize / Recondition"
	case InverterStateBatterySafe:
		return "BatterySafe"
	case InverterStateExternalControl:
		return "External control"
	case InverterStateUnavailable:
		return "Unavailable"
	}
	return ""
}

// MarshalText encodes the value as its name (see String), e.g. for JSON.
func (s InverterState) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}
