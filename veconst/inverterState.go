package veconst

type InverterState uint8
type InverterStateFactoryType struct{}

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

var inverterStateMap = map[InverterState]string{
	InverterStateOff:                "Off",
	InverterStateLowPower:           "Low Power",
	InverterStateFault:              "Fault",
	InverterStateBulk:               "Bulk",
	InverterStateAbsorption:         "Absorption",
	InverterStateFloat:              "Float",
	InverterStateStorage:            "Storage",
	InverterStateEqualize:           "Equalize",
	InverterStatePassthru:           "Passthru",
	InverterStateInverting:          "Inverting",
	InverterStatePowerAssist:        "Power assist",
	InverterStatePowerSupply:        "Power supply",
	InverterStateSustain:            "Sustain",
	InverterStateWakeUp:             "Wake-Up",
	InverterStateRepeatedAbsorption: "Repeated absorption",
	InverterStateAutoEqualize:       "Auto equalize / Recondition",
	InverterStateBatterySafe:        "BatterySafe",
	InverterStateExternalControl:    "External control",
	InverterStateUnavailable:        "Unavailable",
}
var InverterStateFactory InverterStateFactoryType

func (f InverterStateFactoryType) New(v uint8) (InverterState, error) {
	s := InverterState(v)
	if _, ok := inverterStateMap[s]; !ok {
		return InverterStateUnavailable, ErrInvalidEnumIdx
	}
	return s, nil
}

func (f InverterStateFactoryType) NewEnum(v int) (Enum, error) {
	u, err := enumIdxToUint8(v)
	if err != nil {
		return nil, err
	}
	return f.New(u)
}

func (f InverterStateFactoryType) IntToStringMap() map[int]string {
	ret := make(map[int]string, len(inverterStateMap))
	for k, v := range inverterStateMap {
		ret[int(k)] = v
	}
	return ret
}

func (s InverterState) Idx() int {
	return int(s)
}

func (s InverterState) String() string {
	if v, ok := inverterStateMap[s]; ok {
		return v
	}
	return ""
}
