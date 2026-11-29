package veconst

type BooleanInactiveActive uint8

const (
	BooleanInactive BooleanInactiveActive = 0
	BooleanActive   BooleanInactiveActive = 1
)

type BooleanInactiveActiveFactoryType struct{}

var BooleanInactiveActiveFactory BooleanInactiveActiveFactoryType

func (BooleanInactiveActiveFactoryType) New(v uint8) BooleanInactiveActive {
	return BooleanInactiveActive(v)
}

func (BooleanInactiveActiveFactoryType) NewEnum(v int) Enum {
	return BooleanInactiveActive(v)
}

func (f BooleanInactiveActiveFactoryType) IntToStringMap() map[int]string {
	return intToStringMap(f)
}

func (BooleanInactiveActiveFactoryType) List() []BooleanInactiveActive {
	return []BooleanInactiveActive{BooleanInactive, BooleanActive}
}

func (s BooleanInactiveActive) Idx() int {
	return int(s)
}

func (s BooleanInactiveActive) Valid() bool {
	switch s {
	case BooleanInactive, BooleanActive:
		return true
	}
	return false
}

func (s BooleanInactiveActive) String() string {
	switch s {
	case BooleanInactive:
		return "Inactive"
	case BooleanActive:
		return "Active"
	}
	return ""
}
