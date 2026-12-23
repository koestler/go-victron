package veconst

import "math"

type SolarChargerState uint8

const (
	SolarChargerStateNotCharging        SolarChargerState = 0
	SolarChargerStateFault              SolarChargerState = 2
	SolarChargerStateBulkCharging       SolarChargerState = 3
	SolarChargerStateAbsorptionCharging SolarChargerState = 4
	SolarChargerStateFloatCharging      SolarChargerState = 5
	SolarChargerStateManualEqualise     SolarChargerState = 7
	SolarChargerStateWakeUp             SolarChargerState = 245
	SolarChargerStateAutoEqualise       SolarChargerState = 247
	SolarChargerStateExternalControl    SolarChargerState = 252
	SolarChargerStateUnavailable        SolarChargerState = 255
)

type SolarChargerStateFactoryType struct{}

var SolarChargerStateFactory SolarChargerStateFactoryType

func (SolarChargerStateFactoryType) New(v uint8) SolarChargerState { return SolarChargerState(v) }

func (SolarChargerStateFactoryType) NewEnum(v int) Enum {
	if v < 0 || v > math.MaxUint8 {
		return invalidEnum{v}
	}
	return SolarChargerState(v)
}

func (f SolarChargerStateFactoryType) IntToStringMap() map[int]string { return intToStringMap(f) }

func (SolarChargerStateFactoryType) List() []SolarChargerState {
	return []SolarChargerState{
		SolarChargerStateNotCharging,
		SolarChargerStateFault,
		SolarChargerStateBulkCharging,
		SolarChargerStateAbsorptionCharging,
		SolarChargerStateFloatCharging,
		SolarChargerStateManualEqualise,
		SolarChargerStateWakeUp,
		SolarChargerStateAutoEqualise,
		SolarChargerStateExternalControl,
		SolarChargerStateUnavailable,
	}
}

func (s SolarChargerState) Idx() int {
	return int(s)
}

func (s SolarChargerState) Valid() bool {
	switch s {
	case SolarChargerStateNotCharging,
		SolarChargerStateFault,
		SolarChargerStateBulkCharging,
		SolarChargerStateAbsorptionCharging,
		SolarChargerStateFloatCharging,
		SolarChargerStateManualEqualise,
		SolarChargerStateWakeUp,
		SolarChargerStateAutoEqualise,
		SolarChargerStateExternalControl,
		SolarChargerStateUnavailable:
		return true
	}
	return false
}

func (s SolarChargerState) String() string {
	switch s {
	case SolarChargerStateNotCharging:
		return "Not charging"
	case SolarChargerStateFault:
		return "Fault"
	case SolarChargerStateBulkCharging:
		return "Bulk Charging"
	case SolarChargerStateAbsorptionCharging:
		return "Absorption Charging"
	case SolarChargerStateFloatCharging:
		return "Float Charging"
	case SolarChargerStateManualEqualise:
		return "Manual Equalise"
	case SolarChargerStateWakeUp:
		return "Wake-Up"
	case SolarChargerStateAutoEqualise:
		return "Auto Equalise"
	case SolarChargerStateExternalControl:
		return "External Control"
	case SolarChargerStateUnavailable:
		return "Unavailable"
	}
	return ""
}

// MarshalText encodes the value as its name (see String), e.g. for JSON.
func (s SolarChargerState) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}
