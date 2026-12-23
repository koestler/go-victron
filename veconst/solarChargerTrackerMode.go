package veconst

import "math"

type SolarChargerTrackerMode uint8

const (
	SolarChargerTrackerModeOff                   SolarChargerTrackerMode = 0
	SolarChargerTrackerModeVoltageCurrentLimited SolarChargerTrackerMode = 1
	SolarChargerTrackerModeMPPTracker            SolarChargerTrackerMode = 2
)

type SolarChargerTrackerModeFactoryType struct{}

var SolarChargerTrackerModeFactory SolarChargerTrackerModeFactoryType

func (SolarChargerTrackerModeFactoryType) New(v uint8) SolarChargerTrackerMode {
	return SolarChargerTrackerMode(v)
}

func (SolarChargerTrackerModeFactoryType) NewEnum(v int) Enum {
	if v < 0 || v > math.MaxUint8 {
		return invalidEnum{v}
	}
	return SolarChargerTrackerMode(v)
}

func (f SolarChargerTrackerModeFactoryType) IntToStringMap() map[int]string {
	return intToStringMap(f)
}

func (SolarChargerTrackerModeFactoryType) List() []SolarChargerTrackerMode {
	return []SolarChargerTrackerMode{
		SolarChargerTrackerModeOff,
		SolarChargerTrackerModeVoltageCurrentLimited,
		SolarChargerTrackerModeMPPTracker,
	}
}

func (s SolarChargerTrackerMode) Idx() int {
	return int(s)
}

func (s SolarChargerTrackerMode) Valid() bool {
	switch s {
	case SolarChargerTrackerModeOff, SolarChargerTrackerModeVoltageCurrentLimited, SolarChargerTrackerModeMPPTracker:
		return true
	}
	return false
}

func (s SolarChargerTrackerMode) String() string {
	switch s {
	case SolarChargerTrackerModeOff:
		return "Off"
	case SolarChargerTrackerModeVoltageCurrentLimited:
		return "Voltage/current limited"
	case SolarChargerTrackerModeMPPTracker:
		return "MPP tracker"
	}
	return ""
}

// MarshalText encodes the value as its name (see String), e.g. for JSON.
func (s SolarChargerTrackerMode) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}
