package veconst

import "math"

type InverterWarningReason uint8
type InverterWarningReasons uint16

const (
	InverterWarningReasonLowBatVoltage  InverterWarningReason = 0
	InverterWarningReasonHighBatVoltage InverterWarningReason = 1
	InverterWarningReasonLowTemp        InverterWarningReason = 5
	InverterWarningReasonHighTemp       InverterWarningReason = 6
	InverterWarningReasonOverload       InverterWarningReason = 8
	InverterWarningReasonPoorDC         InverterWarningReason = 9
	InverterWarningReasonLowAcVoltage   InverterWarningReason = 10
	InverterWarningReasonHighAcVoltage  InverterWarningReason = 11
)

type InverterWarningReasonsFactoryType struct{}

var InverterWarningReasonFactory InverterWarningReasonsFactoryType

func (InverterWarningReasonsFactoryType) New(v uint16) InverterWarningReasons {
	return InverterWarningReasons(v)
}

func (InverterWarningReasonsFactoryType) NewFieldList(v uint) EnumSet {
	if v > math.MaxUint16 {
		return invalidEnumSet{v}
	}
	return InverterWarningReasons(v)
}

func (f InverterWarningReasonsFactoryType) IntToStringMap() map[int]string {
	return intToStringMap(f)
}

func (InverterWarningReasonsFactoryType) List() []InverterWarningReason {
	return []InverterWarningReason{
		InverterWarningReasonLowBatVoltage,
		InverterWarningReasonHighBatVoltage,
		InverterWarningReasonLowTemp,
		InverterWarningReasonHighTemp,
		InverterWarningReasonOverload,
		InverterWarningReasonPoorDC,
		InverterWarningReasonLowAcVoltage,
		InverterWarningReasonHighAcVoltage,
	}
}

func (l InverterWarningReasons) Decode() map[InverterWarningReason]bool {
	list := InverterWarningReasonFactory.List()
	ret := make(map[InverterWarningReason]bool, len(list))
	for _, i := range list {
		ret[i] = l&(1<<i) != 0
	}
	return ret
}

// Valid returns true when only known bits are set.
func (l InverterWarningReasons) Valid() bool {
	return uint32(l)&^knownBits(InverterWarningReasonFactory) == 0
}

func (l InverterWarningReasons) Fields() map[Enum]bool {
	m := l.Decode()
	ret := make(map[Enum]bool, len(m))
	for i, v := range m {
		ret[i] = v
	}
	return ret
}

func (s InverterWarningReason) Idx() int {
	return int(s)
}

func (s InverterWarningReason) Valid() bool {
	switch s {
	case InverterWarningReasonLowBatVoltage, InverterWarningReasonHighBatVoltage,
		InverterWarningReasonLowTemp, InverterWarningReasonHighTemp,
		InverterWarningReasonOverload, InverterWarningReasonPoorDC,
		InverterWarningReasonLowAcVoltage, InverterWarningReasonHighAcVoltage:
		return true
	}
	return false
}

func (s InverterWarningReason) String() string {
	switch s {
	case InverterWarningReasonLowBatVoltage:
		return "Low battery voltage"
	case InverterWarningReasonHighBatVoltage:
		return "High battery voltage"
	case InverterWarningReasonLowTemp:
		return "Low temperature"
	case InverterWarningReasonHighTemp:
		return "High temperature"
	case InverterWarningReasonOverload:
		return "Overload"
	case InverterWarningReasonPoorDC:
		return "Poor DC connection"
	case InverterWarningReasonLowAcVoltage:
		return "Low AC-output voltage"
	case InverterWarningReasonHighAcVoltage:
		return "High AC-output voltage"
	}
	return ""
}

// MarshalText encodes the value as its name (see String), e.g. for JSON.
func (s InverterWarningReason) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}

func (l InverterWarningReasons) SetNames() []string { return setNames(l) }

// MarshalJSON encodes the value as an array of the names of its set fields.
func (l InverterWarningReasons) MarshalJSON() ([]byte, error) { return marshalSet(l) }
