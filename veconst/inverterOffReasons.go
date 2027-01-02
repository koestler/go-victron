package veconst

import "math"

type InverterOffReason uint8
type InverterOffReasons uint32

const (
	InverterOffReasonNoInputPower    InverterOffReason = 0
	InverterOffReasonSoftPowerButton InverterOffReason = 2
	InverterOffReasonRemoteInput     InverterOffReason = 3
	InverterOffReasonInternal        InverterOffReason = 4
	InverterOffReasonPayGo           InverterOffReason = 5
)

type InverterOffReasonsFactoryType struct{}

var InverterOffReasonsFactory InverterOffReasonsFactoryType

func (InverterOffReasonsFactoryType) New(v uint32) InverterOffReasons {
	return InverterOffReasons(v)
}

func (InverterOffReasonsFactoryType) NewFieldList(v uint) EnumSet {
	if v > math.MaxUint32 {
		return invalidEnumSet{v}
	}
	return InverterOffReasons(v)
}

func (f InverterOffReasonsFactoryType) IntToStringMap() map[int]string { return intToStringMap(f) }

func (InverterOffReasonsFactoryType) List() []InverterOffReason {
	return []InverterOffReason{
		InverterOffReasonNoInputPower,
		InverterOffReasonSoftPowerButton,
		InverterOffReasonRemoteInput,
		InverterOffReasonInternal,
		InverterOffReasonPayGo,
	}
}

func (l InverterOffReasons) Decode() map[InverterOffReason]bool {
	list := InverterOffReasonsFactory.List()
	ret := make(map[InverterOffReason]bool, len(list))
	for _, i := range list {
		ret[i] = l&(1<<i) != 0
	}
	return ret
}

// Valid returns true when only known bits are set.
func (l InverterOffReasons) Valid() bool {
	return uint32(l)&^knownBits(InverterOffReasonsFactory) == 0
}

func (l InverterOffReasons) Fields() map[Enum]bool {
	m := l.Decode()
	ret := make(map[Enum]bool, len(m))
	for i, v := range m {
		ret[i] = v
	}
	return ret
}

func (s InverterOffReason) Idx() int {
	return int(s)
}

func (s InverterOffReason) Valid() bool {
	switch s {
	case InverterOffReasonNoInputPower, InverterOffReasonSoftPowerButton,
		InverterOffReasonRemoteInput, InverterOffReasonInternal,
		InverterOffReasonPayGo:
		return true
	}
	return false
}

func (s InverterOffReason) String() string {
	switch s {
	case InverterOffReasonNoInputPower:
		return "No input power"
	case InverterOffReasonSoftPowerButton:
		return "Soft power button or SW controller"
	case InverterOffReasonRemoteInput:
		return "HW remote input connector"
	case InverterOffReasonInternal:
		return "Internal reason (see alarm reason)"
	case InverterOffReasonPayGo:
		return "PayGo, out of credit, need token"
	}
	return ""
}

// MarshalText encodes the value as its name (see String), e.g. for JSON.
func (s InverterOffReason) MarshalText() ([]byte, error) {
	return []byte(s.String()), nil
}

func (l InverterOffReasons) SetNames() []string { return setNames(l) }

// MarshalJSON encodes the value as an array of the names of its set fields.
func (l InverterOffReasons) MarshalJSON() ([]byte, error) { return marshalSet(l) }
