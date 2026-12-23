package veconst

import "math"

type VeBusAlarm uint8

const (
	VeBusAlarmNoAlarm   VeBusAlarm = 0
	VeBusAlarmWarning   VeBusAlarm = 1
	VeBusAlarmAlarm     VeBusAlarm = 2
	VeBusAlarmUndefined VeBusAlarm = 3
)

type VeBusAlarmFactoryType struct{}

var VeBusAlarmFactory VeBusAlarmFactoryType

func (VeBusAlarmFactoryType) New(v uint8) VeBusAlarm { return VeBusAlarm(v) }

func (VeBusAlarmFactoryType) NewEnum(v int) Enum {
	if v < 0 || v > math.MaxUint8 {
		return invalidEnum{v}
	}
	return VeBusAlarm(v)
}

func (f VeBusAlarmFactoryType) IntToStringMap() map[int]string { return intToStringMap(f) }

func (VeBusAlarmFactoryType) List() []VeBusAlarm {
	return []VeBusAlarm{
		VeBusAlarmNoAlarm,
		VeBusAlarmWarning,
		VeBusAlarmAlarm,
		VeBusAlarmUndefined,
	}
}

func (s VeBusAlarm) Idx() int {
	return int(s)
}

func (s VeBusAlarm) Valid() bool {
	switch s {
	case VeBusAlarmNoAlarm, VeBusAlarmWarning, VeBusAlarmAlarm, VeBusAlarmUndefined:
		return true
	}
	return false
}

func (s VeBusAlarm) String() string {
	switch s {
	case VeBusAlarmNoAlarm:
		return "No Alarm"
	case VeBusAlarmWarning:
		return "Warning"
	case VeBusAlarmAlarm:
		return "Alarm"
	case VeBusAlarmUndefined:
		return "Undefined"
	}
	return ""
}

// MarshalText encodes the value as its name (see String), e.g. for JSON.
func (s VeBusAlarm) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}
