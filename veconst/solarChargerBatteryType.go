package veconst

import "math"

type SolarChargerBatteryType uint8

const (
	SolarChargerBatteryTypeGelLongLife           SolarChargerBatteryType = 1
	SolarChargerBatteryTypeGelDeepDischargeMode1 SolarChargerBatteryType = 2
	SolarChargerBatteryTypeGelDeepDischargeMode2 SolarChargerBatteryType = 3
	SolarChargerBatteryTypeAGMDeepDischargeMode3 SolarChargerBatteryType = 4
	SolarChargerBatteryTypeTubularMode1          SolarChargerBatteryType = 5
	SolarChargerBatteryTypeTubularMode2          SolarChargerBatteryType = 6
	SolarChargerBatteryTypeTubularMode3          SolarChargerBatteryType = 7
	SolarChargerBatteryTypeLiFePO4               SolarChargerBatteryType = 8
	SolarChargerBatteryTypeUserDefined           SolarChargerBatteryType = 255
)

type SolarChargerBatteryTypeFactoryType struct{}

var SolarChargerBatteryTypeFactory SolarChargerBatteryTypeFactoryType

func (SolarChargerBatteryTypeFactoryType) New(v uint8) SolarChargerBatteryType {
	return SolarChargerBatteryType(v)
}

func (SolarChargerBatteryTypeFactoryType) NewEnum(v int) Enum {
	if v < 0 || v > math.MaxUint8 {
		return invalidEnum{v}
	}
	return SolarChargerBatteryType(v)
}

func (f SolarChargerBatteryTypeFactoryType) IntToStringMap() map[int]string {
	return intToStringMap(f)
}

func (SolarChargerBatteryTypeFactoryType) List() []SolarChargerBatteryType {
	return []SolarChargerBatteryType{
		SolarChargerBatteryTypeGelLongLife,
		SolarChargerBatteryTypeGelDeepDischargeMode1,
		SolarChargerBatteryTypeGelDeepDischargeMode2,
		SolarChargerBatteryTypeAGMDeepDischargeMode3,
		SolarChargerBatteryTypeTubularMode1,
		SolarChargerBatteryTypeTubularMode2,
		SolarChargerBatteryTypeTubularMode3,
		SolarChargerBatteryTypeLiFePO4,
		SolarChargerBatteryTypeUserDefined,
	}
}

func (s SolarChargerBatteryType) Idx() int {
	return int(s)
}

func (s SolarChargerBatteryType) Valid() bool {
	switch s {
	case SolarChargerBatteryTypeGelLongLife,
		SolarChargerBatteryTypeGelDeepDischargeMode1,
		SolarChargerBatteryTypeGelDeepDischargeMode2,
		SolarChargerBatteryTypeAGMDeepDischargeMode3,
		SolarChargerBatteryTypeTubularMode1,
		SolarChargerBatteryTypeTubularMode2,
		SolarChargerBatteryTypeTubularMode3,
		SolarChargerBatteryTypeLiFePO4,
		SolarChargerBatteryTypeUserDefined:
		return true
	}
	return false
}

func (s SolarChargerBatteryType) String() string {
	switch s {
	case SolarChargerBatteryTypeGelLongLife:
		return "Gel Victron Long Life (14.1V)"
	case SolarChargerBatteryTypeGelDeepDischargeMode1:
		return "Gel Victron Deep discharge (14.3V)"
	case SolarChargerBatteryTypeGelDeepDischargeMode2:
		return "Gel Victron Deep discharge (14.4V)"
	case SolarChargerBatteryTypeAGMDeepDischargeMode3:
		return "AGM Victron Deep discharge (14.7V)"
	case SolarChargerBatteryTypeTubularMode1:
		return "Tubular plate cyclic mode 1 (14.9V)"
	case SolarChargerBatteryTypeTubularMode2:
		return "Tubular plate cyclic mode 2 (15.1V)"
	case SolarChargerBatteryTypeTubularMode3:
		return "Tubular plate cyclic mode 3 (15.3V)"
	case SolarChargerBatteryTypeLiFePO4:
		return "LiFePO4 (14.2V)"
	case SolarChargerBatteryTypeUserDefined:
		return "User defined"
	}
	return ""
}

// MarshalText encodes the value as its name (see String), e.g. for JSON.
func (s SolarChargerBatteryType) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}
