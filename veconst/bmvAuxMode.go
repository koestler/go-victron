package veconst

type BmvAuxMode uint8

const (
	BmvAuxModeStarterVoltage  BmvAuxMode = 0
	BmvAuxModeMidpointVoltage BmvAuxMode = 1
	BmvAuxModeTemperature     BmvAuxMode = 2
	BmvAuxModeDisabled        BmvAuxMode = 3
)

type BmvAuxModeFactoryType struct{}

var BmvAuxModeFactory BmvAuxModeFactoryType

func (BmvAuxModeFactoryType) New(v uint8) BmvAuxMode { return BmvAuxMode(v) }

func (BmvAuxModeFactoryType) NewEnum(v int) Enum {
	return BmvAuxMode(v)
}

func (f BmvAuxModeFactoryType) IntToStringMap() map[int]string { return intToStringMap(f) }

func (BmvAuxModeFactoryType) List() []BmvAuxMode {
	return []BmvAuxMode{BmvAuxModeStarterVoltage, BmvAuxModeMidpointVoltage, BmvAuxModeTemperature, BmvAuxModeDisabled}
}

func (s BmvAuxMode) Idx() int {
	return int(s)
}

func (s BmvAuxMode) Valid() bool {
	switch s {
	case BmvAuxModeStarterVoltage, BmvAuxModeMidpointVoltage, BmvAuxModeTemperature, BmvAuxModeDisabled:
		return true
	}
	return false
}

func (s BmvAuxMode) String() string {
	switch s {
	case BmvAuxModeStarterVoltage:
		return "Starter voltage"
	case BmvAuxModeMidpointVoltage:
		return "Mid-point voltage"
	case BmvAuxModeTemperature:
		return "Temperature"
	case BmvAuxModeDisabled:
		return "Disabled"
	}
	return ""
}
