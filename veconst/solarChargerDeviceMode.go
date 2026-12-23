package veconst

import "math"

type SolarChargerDeviceMode uint8

const (
	SolarChargerDeviceModeOff  SolarChargerDeviceMode = 0
	SolarChargerDeviceModeOff4 SolarChargerDeviceMode = 4
	SolarChargerDeviceModeOn   SolarChargerDeviceMode = 1
)

type SolarChargerDeviceModeFactoryType struct{}

var SolarChargerDeviceModeFactory SolarChargerDeviceModeFactoryType

func (SolarChargerDeviceModeFactoryType) New(v uint8) SolarChargerDeviceMode {
	return SolarChargerDeviceMode(v)
}

func (SolarChargerDeviceModeFactoryType) NewEnum(v int) Enum {
	if v < 0 || v > math.MaxUint8 {
		return invalidEnum{v}
	}
	return SolarChargerDeviceMode(v)
}

func (f SolarChargerDeviceModeFactoryType) IntToStringMap() map[int]string {
	return intToStringMap(f)
}

func (SolarChargerDeviceModeFactoryType) List() []SolarChargerDeviceMode {
	return []SolarChargerDeviceMode{
		SolarChargerDeviceModeOff,
		SolarChargerDeviceModeOff4,
		SolarChargerDeviceModeOn,
	}
}

func (s SolarChargerDeviceMode) Idx() int {
	return int(s)
}

func (s SolarChargerDeviceMode) Valid() bool {
	switch s {
	case SolarChargerDeviceModeOff, SolarChargerDeviceModeOff4, SolarChargerDeviceModeOn:
		return true
	}
	return false
}

func (s SolarChargerDeviceMode) String() string {
	switch s {
	case SolarChargerDeviceModeOff:
		return "Charger Off"
	case SolarChargerDeviceModeOff4:
		return "Charger Off"
	case SolarChargerDeviceModeOn:
		return "Charger On"
	}
	return ""
}

// MarshalText encodes the value as its name (see String), e.g. for JSON.
func (s SolarChargerDeviceMode) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}
