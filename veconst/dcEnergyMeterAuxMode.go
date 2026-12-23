package veconst

import "math"

type DcEnergyMeterAuxMode uint8

const (
	DcEnergyMeterAuxModeAuxVoltage  DcEnergyMeterAuxMode = 0
	DcEnergyMeterAuxModeTemperature DcEnergyMeterAuxMode = 2
	DcEnergyMeterAuxModeDisabled    DcEnergyMeterAuxMode = 3
)

type DcEnergyMeterAuxModeFactoryType struct{}

var DcEnergyMeterAuxModeFactory DcEnergyMeterAuxModeFactoryType

func (DcEnergyMeterAuxModeFactoryType) New(v uint8) DcEnergyMeterAuxMode {
	return DcEnergyMeterAuxMode(v)
}

func (DcEnergyMeterAuxModeFactoryType) NewEnum(v int) Enum {
	if v < 0 || v > math.MaxUint8 {
		return invalidEnum{v}
	}
	return DcEnergyMeterAuxMode(v)
}

func (f DcEnergyMeterAuxModeFactoryType) IntToStringMap() map[int]string {
	return intToStringMap(f)
}

func (DcEnergyMeterAuxModeFactoryType) List() []DcEnergyMeterAuxMode {
	return []DcEnergyMeterAuxMode{DcEnergyMeterAuxModeAuxVoltage, DcEnergyMeterAuxModeTemperature, DcEnergyMeterAuxModeDisabled}
}

func (s DcEnergyMeterAuxMode) Idx() int {
	return int(s)
}

func (s DcEnergyMeterAuxMode) Valid() bool {
	switch s {
	case DcEnergyMeterAuxModeAuxVoltage, DcEnergyMeterAuxModeTemperature, DcEnergyMeterAuxModeDisabled:
		return true
	}
	return false
}

func (s DcEnergyMeterAuxMode) String() string {
	switch s {
	case DcEnergyMeterAuxModeAuxVoltage:
		return "Aux voltage"
	case DcEnergyMeterAuxModeTemperature:
		return "Temperature"
	case DcEnergyMeterAuxModeDisabled:
		return "Disabled"
	}
	return ""
}

// MarshalText encodes the value as its name (see String), e.g. for JSON.
func (s DcEnergyMeterAuxMode) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}
