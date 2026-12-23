package veconst

import "math"

type SolarChargerBatteryVoltage uint8

const (
	SolarChargerBatteryVoltageAutoDetect SolarChargerBatteryVoltage = 0
	SolarChargerBatteryVoltage12V        SolarChargerBatteryVoltage = 12
	SolarChargerBatteryVoltage24V        SolarChargerBatteryVoltage = 24
	SolarChargerBatteryVoltage36V        SolarChargerBatteryVoltage = 36
	SolarChargerBatteryVoltage48V        SolarChargerBatteryVoltage = 48
)

type SolarChargerBatteryVoltageFactoryType struct{}

var SolarChargerBatteryVoltageFactory SolarChargerBatteryVoltageFactoryType

func (SolarChargerBatteryVoltageFactoryType) New(v uint8) SolarChargerBatteryVoltage {
	return SolarChargerBatteryVoltage(v)
}

func (SolarChargerBatteryVoltageFactoryType) NewEnum(v int) Enum {
	if v < 0 || v > math.MaxUint8 {
		return invalidEnum{v}
	}
	return SolarChargerBatteryVoltage(v)
}

func (f SolarChargerBatteryVoltageFactoryType) IntToStringMap() map[int]string {
	return intToStringMap(f)
}

func (SolarChargerBatteryVoltageFactoryType) List() []SolarChargerBatteryVoltage {
	return []SolarChargerBatteryVoltage{
		SolarChargerBatteryVoltageAutoDetect,
		SolarChargerBatteryVoltage12V,
		SolarChargerBatteryVoltage24V,
		SolarChargerBatteryVoltage36V,
		SolarChargerBatteryVoltage48V,
	}
}

func (s SolarChargerBatteryVoltage) Idx() int {
	return int(s)
}

func (s SolarChargerBatteryVoltage) Valid() bool {
	switch s {
	case SolarChargerBatteryVoltageAutoDetect,
		SolarChargerBatteryVoltage12V,
		SolarChargerBatteryVoltage24V,
		SolarChargerBatteryVoltage36V,
		SolarChargerBatteryVoltage48V:
		return true
	}
	return false
}

func (s SolarChargerBatteryVoltage) String() string {
	switch s {
	case SolarChargerBatteryVoltageAutoDetect:
		return "Auto detection at startup"
	case SolarChargerBatteryVoltage12V:
		return "12V battery"
	case SolarChargerBatteryVoltage24V:
		return "24V battery"
	case SolarChargerBatteryVoltage36V:
		return "36V battery"
	case SolarChargerBatteryVoltage48V:
		return "48V battery"
	}
	return ""
}

// MarshalText encodes the value as its name (see String), e.g. for JSON.
func (s SolarChargerBatteryVoltage) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}
