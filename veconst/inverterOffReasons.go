package veconst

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
	ret := make(map[InverterOffReason]bool)
	for i := InverterOffReason(0); i < 32; i++ {
		if i.Valid() {
			ret[i] = l&(1<<i) != 0
		}
	}
	return ret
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
