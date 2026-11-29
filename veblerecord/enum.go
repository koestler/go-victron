package veblerecord

import "github.com/koestler/go-victron/veconst"

// orUnknown returns the given unknown value when v is not a known enum value.
// This way, an unknown value does not fail decoding the whole record.
func orUnknown[T veconst.Enum](v, unknown T) T {
	if v.Valid() {
		return v
	}
	return unknown
}
