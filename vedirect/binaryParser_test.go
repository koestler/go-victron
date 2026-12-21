package vedirect

import (
	"errors"
	"testing"
)

func TestLittleEndianBytesToUint(t *testing.T) {
	var tests = []struct {
		inp    []byte
		expect uint64
	}{
		{[]byte{0x00, 0x00}, 0},
		{[]byte{0x01, 0x00}, 1},
		{[]byte{0x01, 0x00, 0x00}, 1},
		{[]byte{0xFF, 0xFF, 0xFF}, 16777215},
		{[]byte{0x01, 0x00, 0x00, 0x00}, 1},
		{[]byte{0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}, 1},
		{[]byte{0x00, 0x01}, 256},
		{[]byte{0x01, 0x01}, 257},
		{[]byte{0xFF, 0xFF, 0xFF, 0xFF}, 4294967295},
	}

	for _, tc := range tests {
		got := littleEndianBytesToUint(tc.inp)
		if tc.expect != got {
			t.Errorf("expect %d but got %d for input %x", tc.expect, got, tc.inp)
		}
	}
}

func TestLittleEndianBytesToInt(t *testing.T) {
	var tests = []struct {
		inp    []byte
		expect int64
	}{
		{[]byte{0x00, 0x00}, 0},
		{[]byte{0x01}, 1},
		{[]byte{0x01, 0x00}, 1},
		{[]byte{0x01, 0x00, 0x00}, 1},
		{[]byte{0xFF, 0xFF, 0xFF}, -1},
		{[]byte{0x00, 0x00, 0x80}, -8388608},
		{[]byte{0xFF, 0xFF, 0x7F}, 8388607},
		{[]byte{0x01, 0x00, 0x00, 0x00}, 1},
		{[]byte{0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}, 1},
		{[]byte{0x00, 0x01}, 256},
		{[]byte{0x01, 0x01}, 257},
		{[]byte{0xFF, 0xFF}, -1},
		{[]byte{0xFF, 0xFF, 0xFF, 0xFF}, -1},
		{[]byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}, -1},
	}

	for _, tc := range tests {
		got, err := littleEndianBytesToInt(tc.inp)
		if err != nil {
			t.Errorf("littleEndianBytesToInt failed: %s", err)
		}
		if tc.expect != got {
			t.Errorf("expect %d but got %d for input %x", tc.expect, got, tc.inp)
		}
	}

	if _, err := littleEndianBytesToInt([]byte{0x01, 0x00, 0x00, 0x00, 0x00}); err == nil {
		t.Errorf("expect error for length=5")
	}
}

func TestIsNA(t *testing.T) {
	var tests = []struct {
		inp     []byte
		expectU bool
		expectI bool
	}{
		{nil, false, false},
		{[]byte{}, false, false},
		{[]byte{0xFF}, true, false},
		{[]byte{0x7F}, false, true},
		{[]byte{0x00}, false, false},
		{[]byte{0xFF, 0xFF}, true, false},
		{[]byte{0xFF, 0x7F}, false, true},
		{[]byte{0x7F, 0xFF}, false, false},
		{[]byte{0xFF, 0xFF, 0xFF}, true, false},
		{[]byte{0xFF, 0xFF, 0x7F}, false, true},
		{[]byte{0xFF, 0xFF, 0xFF, 0xFF}, true, false},
		{[]byte{0xFF, 0xFF, 0xFF, 0x7F}, false, true},
		{[]byte{0xFE, 0xFF, 0xFF, 0x7F}, false, false},
		{[]byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF}, false, false},
		{[]byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}, false, false},
		{[]byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}, true, false},
		{[]byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0x7F}, false, true},
		{[]byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}, false, false},
	}

	for _, test := range tests {
		if got := isNAUint(test.inp); got != test.expectU {
			t.Errorf("isNAUint(%x) = %v, expected %v", test.inp, got, test.expectU)
		}
		if got := isNAInt(test.inp); got != test.expectI {
			t.Errorf("isNAInt(%x) = %v, expected %v", test.inp, got, test.expectI)
		}
	}
}

func TestValidateUintLength(t *testing.T) {
	for n := 0; n <= 9; n++ {
		err := validateUintLength(make([]byte, n))
		switch n {
		case 1, 2, 3, 4, 8:
			if err != nil {
				t.Errorf("length=%d: unexpected error %v", n, err)
			}
		default:
			if err == nil {
				t.Errorf("length=%d: expected error", n)
			} else if !errors.Is(err, ErrInvalidRegisterData) || !errors.Is(err, ErrProtocol) {
				t.Errorf("length=%d: expected ErrInvalidRegisterData wrapping ErrProtocol, got %v", n, err)
			}
		}
	}
}
