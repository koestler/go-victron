package veconst

import "math"

type InverterMode uint8

const (
	InverterModeInverterOn InverterMode = 2
	InverterModeDeviceOn   InverterMode = 3
	InverterModeDeviceOff  InverterMode = 4
	InverterModeEcoMode    InverterMode = 5
	InverterModeHibernate  InverterMode = 0xFD
)

type InverterModeFactoryType struct{}

var InverterModeFactory InverterModeFactoryType

func (InverterModeFactoryType) New(v uint8) InverterMode { return InverterMode(v) }

func (InverterModeFactoryType) NewEnum(v int) Enum {
	if v < 0 || v > math.MaxUint8 {
		return invalidEnum{v}
	}
	return InverterMode(v)
}

func (f InverterModeFactoryType) IntToStringMap() map[int]string { return intToStringMap(f) }

func (InverterModeFactoryType) List() []InverterMode {
	return []InverterMode{InverterModeInverterOn, InverterModeDeviceOn, InverterModeDeviceOff, InverterModeEcoMode, InverterModeHibernate}
}

func (s InverterMode) Idx() int {
	return int(s)
}

func (s InverterMode) Valid() bool {
	switch s {
	case InverterModeInverterOn, InverterModeDeviceOn, InverterModeDeviceOff, InverterModeEcoMode, InverterModeHibernate:
		return true
	}
	return false
}

func (s InverterMode) String() string {
	switch s {
	case InverterModeInverterOn:
		return "Inverter On"
	case InverterModeDeviceOn:
		return "Device On"
	case InverterModeDeviceOff:
		return "Device Off"
	case InverterModeEcoMode:
		return "Eco mode"
	case InverterModeHibernate:
		return "Hibernate"
	}
	return ""
}

// MarshalText encodes the value as its name (see String), e.g. for JSON.
func (s InverterMode) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}
