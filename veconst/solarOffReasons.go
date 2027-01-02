package veconst

import "math"

type SolarOffReason uint8
type SolarOffReasons uint32

const (
	SolarOffReasonNoInputPower        SolarOffReason = 0
	SolarOffReasonPhysicalPowerSwitch SolarOffReason = 1
	SolarOffReasonSoftPowerSwitch     SolarOffReason = 2
	SolarOffReasonRemoteInput         SolarOffReason = 3
	SolarOffReasonInternal            SolarOffReason = 4
	SolarOffReasonPayGo               SolarOffReason = 5
	SolarOffReasonBmsShutdown         SolarOffReason = 6
	SolarOffReasonLowTemp             SolarOffReason = 9
)

type SolarOffReasonsFactoryType struct{}

var SolarOffReasonsFactory SolarOffReasonsFactoryType

func (SolarOffReasonsFactoryType) New(v uint32) SolarOffReasons {
	return SolarOffReasons(v)
}

func (SolarOffReasonsFactoryType) NewFieldList(v uint) EnumSet {
	if v > math.MaxUint32 {
		return invalidEnumSet{v}
	}
	return SolarOffReasons(v)
}

func (f SolarOffReasonsFactoryType) IntToStringMap() map[int]string { return intToStringMap(f) }

func (SolarOffReasonsFactoryType) List() []SolarOffReason {
	return []SolarOffReason{
		SolarOffReasonNoInputPower,
		SolarOffReasonPhysicalPowerSwitch,
		SolarOffReasonSoftPowerSwitch,
		SolarOffReasonRemoteInput,
		SolarOffReasonInternal,
		SolarOffReasonPayGo,
		SolarOffReasonBmsShutdown,
		SolarOffReasonLowTemp,
	}
}

func (l SolarOffReasons) Decode() map[SolarOffReason]bool {
	list := SolarOffReasonsFactory.List()
	ret := make(map[SolarOffReason]bool, len(list))
	for _, i := range list {
		ret[i] = l&(1<<i) != 0
	}
	return ret
}

// Valid returns true when only known bits are set.
func (l SolarOffReasons) Valid() bool {
	return uint32(l)&^knownBits(SolarOffReasonsFactory) == 0
}

func (l SolarOffReasons) Fields() map[Enum]bool {
	m := l.Decode()
	ret := make(map[Enum]bool, len(m))
	for i, v := range m {
		ret[i] = v
	}
	return ret
}

func (s SolarOffReason) Idx() int {
	return int(s)
}

func (s SolarOffReason) Valid() bool {
	switch s {
	case SolarOffReasonNoInputPower, SolarOffReasonPhysicalPowerSwitch,
		SolarOffReasonSoftPowerSwitch, SolarOffReasonRemoteInput,
		SolarOffReasonInternal, SolarOffReasonPayGo,
		SolarOffReasonBmsShutdown, SolarOffReasonLowTemp:
		return true
	}
	return false
}

func (s SolarOffReason) String() string {
	switch s {
	case SolarOffReasonNoInputPower:
		return "No input power"
	case SolarOffReasonPhysicalPowerSwitch:
		return "Physical power switch"
	case SolarOffReasonSoftPowerSwitch:
		return "Soft power switch"
	case SolarOffReasonRemoteInput:
		return "Remote input"
	case SolarOffReasonInternal:
		return "Internal reason"
	case SolarOffReasonPayGo:
		return "Pay-as-you-go out of credit"
	case SolarOffReasonBmsShutdown:
		return "BMS shutdown"
	case SolarOffReasonLowTemp:
		return "Battery temperature too low"
	}
	return ""
}

// MarshalText encodes the value as its name (see String), e.g. for JSON.
func (s SolarOffReason) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}

func (l SolarOffReasons) SetNames() []string { return setNames(l) }

// MarshalJSON encodes the value as an array of the names of its set fields.
func (l SolarOffReasons) MarshalJSON() ([]byte, error) { return marshalSet(l) }
