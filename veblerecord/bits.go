package veblerecord

import "math"

// All record layouts are specified as little endian bit fields. Offsets used in this package are relative to the
// start of the decrypted data, i.e. the start bit of the datasheet minus 32 (the size of the record header).

// readBits returns the n (<= 64) bits starting at bit offset start. The caller must ensure that inp is long enough.
func readBits(inp []byte, start, n int) (v uint64) {
	for i := 0; i < n; i++ {
		bit := start + i
		v |= uint64(inp[bit/8]>>(bit%8)&1) << i
	}
	return v
}

// minLen returns the number of bytes needed to hold the given number of bits.
func minLen(bits int) int {
	return (bits + 7) / 8
}

// naUint8 converts a raw uint8 value to float64 where 0xFF means not available.
func naUint8(v uint8) float64 {
	if v == 0xFF {
		return math.NaN()
	}
	return float64(v)
}

// unsignedField decodes an unsigned field. All bits set means not available.
func unsignedField(inp []byte, start, n int, scale float64) float64 {
	v := readBits(inp, start, n)
	if v == 1<<n-1 {
		return math.NaN()
	}
	return scaleValue(float64(v), scale)
}

// signedField decodes a two's complement field. The largest positive value (0x7FFF for 16 bits) means not available.
// Additional raw values that are also treated as not available can be given.
func signedField(inp []byte, start, n int, scale float64, extraNa ...uint64) float64 {
	v := readBits(inp, start, n)
	if v == 1<<(n-1)-1 {
		return math.NaN()
	}
	for _, na := range extraNa {
		if v == na {
			return math.NaN()
		}
	}
	return scaleValue(float64(int64(v<<(64-n))>>(64-n)), scale)
}

// temperatureField decodes a 7 bit temperature in °C with an offset of -40. All bits set means not available.
func temperatureField(inp []byte, start int) float64 {
	v := readBits(inp, start, 7)
	if v == 0x7F {
		return math.NaN()
	}
	return float64(v) - 40
}

// scaleValue multiplies v by scale. Scales below one are applied as a division to avoid rounding errors
// (e.g. 1253 * 0.01 != 1253 / 100).
func scaleValue(v float64, scale float64) float64 {
	if scale < 1 {
		return v / math.Round(1/scale)
	}
	return v * scale
}
