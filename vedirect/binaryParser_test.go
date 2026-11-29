package vedirect

import "testing"

func TestLittleEndianBytesToUint(t *testing.T) {
	var tests = []struct {
		inp    []byte
		expect uint64
	}{
		{[]byte{0x00, 0x00}, 0},
		{[]byte{0x01, 0x00}, 1},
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

	if _, err := littleEndianBytesToInt([]byte{0x01, 0x00, 0x00}); err == nil {
		t.Errorf("expect error for length=3")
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
		{[]byte{0xFF, 0xFF, 0xFF}, false, false},
		{[]byte{0xFF, 0xFF, 0x7F}, false, false},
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
