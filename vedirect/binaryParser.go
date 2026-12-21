package vedirect

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
)

func littleEndianBytesToUint(bytes []byte) (res uint64) {
	for i, b := range bytes {
		res |= uint64(b) << uint(i*8)
		if i >= 7 {
			break
		}
	}
	return
}

func littleEndianBytesToInt(input []byte) (res int64, err error) {
	length := len(input)
	buf := bytes.NewReader(input)

	switch length {
	case 1:
		var v int8
		err = binary.Read(buf, binary.LittleEndian, &v)
		res = int64(v)
	case 2:
		var v int16
		err = binary.Read(buf, binary.LittleEndian, &v)
		res = int64(v)
	case 3:
		u := uint32(input[0]) | uint32(input[1])<<8 | uint32(input[2])<<16
		res = int64(int32(u<<8) >> 8)
	case 4:
		var v int32
		err = binary.Read(buf, binary.LittleEndian, &v)
		res = int64(v)
	case 8:
		var v int64
		err = binary.Read(buf, binary.LittleEndian, &v)
		res = v
	default:
		return 0, fmt.Errorf("%w: unhandled integer length=%d, input=%x", ErrInvalidRegisterData, length, input)
	}

	if err != nil {
		return 0, fmt.Errorf("%w: binary.Read failed: %w", ErrInvalidRegisterData, err)
	}

	return
}

func isNAUint(raw []byte) bool {
	switch len(raw) {
	case 1:
		return raw[0] == math.MaxUint8
	case 2:
		return binary.LittleEndian.Uint16(raw) == math.MaxUint16
	case 3:
		return raw[0] == math.MaxUint8 && raw[1] == math.MaxUint8 && raw[2] == math.MaxUint8
	case 4:
		return binary.LittleEndian.Uint32(raw) == math.MaxUint32
	case 8:
		return binary.LittleEndian.Uint64(raw) == math.MaxUint64
	}
	return false
}

func isNAInt(raw []byte) bool {
	switch len(raw) {
	case 1:
		return raw[0] == math.MaxInt8
	case 2:
		return binary.LittleEndian.Uint16(raw) == math.MaxInt16
	case 3:
		return raw[0] == math.MaxUint8 && raw[1] == math.MaxUint8 && raw[2] == 0x7F
	case 4:
		return binary.LittleEndian.Uint32(raw) == math.MaxInt32
	case 8:
		return binary.LittleEndian.Uint64(raw) == math.MaxInt64
	}
	return false
}

func validateUintLength(raw []byte) error {
	switch len(raw) {
	case 1, 2, 3, 4, 8:
		return nil
	}
	return fmt.Errorf("%w: unsupported unsigned integer length=%d, raw=%x", ErrInvalidRegisterData, len(raw), raw)
}
