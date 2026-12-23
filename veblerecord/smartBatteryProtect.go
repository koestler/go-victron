package veblerecord

import (
	"encoding/binary"
	"fmt"
	"math"
)

// Smart Battery Protect
// Start bits | Start byte | Bit offset | Nr of bits | Meaning               | Units   | Range               | NA value
// 0          | 0          | 0          | 8          | Device state          |         | 0 .. 0xFE           | 0xFF
// 8          | 1          | 0          | 8          | Output state          |         | 0 .. 0xFE           | 0xFF
// 16         | 2          | 0          | 8          | Error code            |         | 0 .. 0xFE           | 0xFF
// 24         | 3          | 0          | 16         | Alarm reason          |         | 0 .. 0xFFFF         |
// 40         | 5          | 0          | 16         | Warning reason        |         | 0 .. 0xFFFF         |
// 56         | 7          | 0          | 16         | Input voltage         | 0.01 V  | -327.68 .. 327.66 V | 0x7FFF
// 72         | 9          | 0          | 16         | Output voltage        | 0.01 V  | 0 .. 655.34 V       | 0xFFFF
// 88         | 11         | 0          | 32         | Off reason            |         | 0 .. 0xFFFFFFFF     |
//
// The datasheet table of this record starts at bit 8 instead of 32, which is a typo. The layout above follows the
// field order and sizes of the datasheet.

// SmartBatteryProtect holds the decoded record. DeviceState, OutputState and ErrorCode are raw values;
// 0xFF means not available, which is exposed as NaN by NumberRegisters.
type SmartBatteryProtect struct {
	DeviceState   uint8   `Description:"Device state"`   // TODO: decode state
	OutputState   uint8   `Description:"Output state"`   // TODO: decode state
	ErrorCode     uint8   `Description:"Error code"`     // TODO: decode
	AlarmReason   uint16  `Description:"Alarm reason"`   // TODO: decode
	WarningReason uint16  `Description:"Warning reason"` // TODO: decode
	InputVoltage  float64 `Description:"Input voltage" Unit:"V"`
	OutputVoltage float64 `Description:"Output voltage" Unit:"V"`
	OffReason     uint32  `Description:"Off reason"` // TODO: decode
}

func DecodeSmartBatteryProtect(inp []byte) (ret SmartBatteryProtect, err error) {
	if len(inp) < minLen(120) {
		err = ErrInputTooShort
		return
	}

	ret.DeviceState = inp[0]
	ret.OutputState = inp[1]
	ret.ErrorCode = inp[2]
	ret.AlarmReason = binary.LittleEndian.Uint16(inp[3:5])
	ret.WarningReason = binary.LittleEndian.Uint16(inp[5:7])

	if v := binary.LittleEndian.Uint16(inp[7:9]); v != 0x7FFF {
		ret.InputVoltage = float64(int16(v)) / 100
	} else {
		ret.InputVoltage = math.NaN()
	}
	if v := binary.LittleEndian.Uint16(inp[9:11]); v != 0xFFFF {
		ret.OutputVoltage = float64(v) / 100
	} else {
		ret.OutputVoltage = math.NaN()
	}

	ret.OffReason = binary.LittleEndian.Uint32(inp[11:15])
	return
}

func (r SmartBatteryProtect) String() string {
	return fmt.Sprintf(
		`DeviceState   = %v
OutputState   = %v
ErrorCode     = %v
AlarmReason   = %v
WarningReason = %v
InputVoltage  = %.2f V
OutputVoltage = %.2f V
OffReason     = %v
`,
		r.DeviceState,
		r.OutputState,
		r.ErrorCode,
		r.AlarmReason,
		r.WarningReason,
		r.InputVoltage,
		r.OutputVoltage,
		r.OffReason,
	)
}
