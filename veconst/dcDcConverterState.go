package veconst

import "math"

type DcDcConverterState uint8

const (
	DcDcConverterStateNotCharging        DcDcConverterState = 0
	DcDcConverterStateFault              DcDcConverterState = 2
	DcDcConverterStateBulkCharging       DcDcConverterState = 3
	DcDcConverterStateAbsorptionCharging DcDcConverterState = 4
	DcDcConverterStateFloatCharging      DcDcConverterState = 5
	DcDcConverterStateManualEqualise     DcDcConverterState = 7
	DcDcConverterStateWakeUp             DcDcConverterState = 245
	DcDcConverterStateAutoEqualise       DcDcConverterState = 247
	DcDcConverterStateExternalControl    DcDcConverterState = 252
	DcDcConverterStateUnavailable        DcDcConverterState = 255
)

type DcDcConverterStateFactoryType struct{}

var DcDcConverterStateFactory DcDcConverterStateFactoryType

func (DcDcConverterStateFactoryType) New(v uint8) DcDcConverterState { return DcDcConverterState(v) }

func (DcDcConverterStateFactoryType) NewEnum(v int) Enum {
	if v < 0 || v > math.MaxUint8 {
		return invalidEnum{v}
	}
	return DcDcConverterState(v)
}

func (f DcDcConverterStateFactoryType) IntToStringMap() map[int]string { return intToStringMap(f) }

func (DcDcConverterStateFactoryType) List() []DcDcConverterState {
	return []DcDcConverterState{
		DcDcConverterStateNotCharging,
		DcDcConverterStateFault,
		DcDcConverterStateBulkCharging,
		DcDcConverterStateAbsorptionCharging,
		DcDcConverterStateFloatCharging,
		DcDcConverterStateManualEqualise,
		DcDcConverterStateWakeUp,
		DcDcConverterStateAutoEqualise,
		DcDcConverterStateExternalControl,
		DcDcConverterStateUnavailable,
	}
}

func (s DcDcConverterState) Idx() int {
	return int(s)
}

func (s DcDcConverterState) Valid() bool {
	switch s {
	case DcDcConverterStateNotCharging,
		DcDcConverterStateFault,
		DcDcConverterStateBulkCharging,
		DcDcConverterStateAbsorptionCharging,
		DcDcConverterStateFloatCharging,
		DcDcConverterStateManualEqualise,
		DcDcConverterStateWakeUp,
		DcDcConverterStateAutoEqualise,
		DcDcConverterStateExternalControl,
		DcDcConverterStateUnavailable:
		return true
	}
	return false
}

func (s DcDcConverterState) String() string {
	switch s {
	case DcDcConverterStateNotCharging:
		return "Not charging"
	case DcDcConverterStateFault:
		return "Fault"
	case DcDcConverterStateBulkCharging:
		return "Bulk Charging"
	case DcDcConverterStateAbsorptionCharging:
		return "Absorption Charging"
	case DcDcConverterStateFloatCharging:
		return "Float Charging"
	case DcDcConverterStateManualEqualise:
		return "Manual Equalise"
	case DcDcConverterStateWakeUp:
		return "Wake-Up"
	case DcDcConverterStateAutoEqualise:
		return "Auto Equalise"
	case DcDcConverterStateExternalControl:
		return "External Control"
	case DcDcConverterStateUnavailable:
		return "Unavailable"
	}
	return ""
}

// MarshalText encodes the value as its name (see String), e.g. for JSON.
func (s DcDcConverterState) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}
