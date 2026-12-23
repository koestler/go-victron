package veblerecord

import (
	"encoding/binary"
	"fmt"
	"math"

	"github.com/koestler/go-victron/veconst"
)

// DC-DC Converter
// Start bits | Nr of bits | Meaning               | Units   | Range               | NA value
// 0          | 8          | Device state          |         | 0 .. 0xFE           | 0xFF
// 8          | 8          | Charger error         |         | 0 .. 0xFE           | 0xFF
// 16         | 16         | Input voltage         | 0.01V   | 0 .. 655.34 V       | 0xFFFF
// 32         | 16         | Output voltage        | 0.01V   | -327.68 .. 327.66 V | 0x7FFF
// 48         | 32         | Off reason            |         | 0 .. 0xFFFFFFFF     |

type DcDcConverter struct {
	DeviceState   veconst.DcDcConverterState `Description:"Device state"`
	ChargerError  veconst.DcDcConverterError `Description:"Charger error"`
	InputVoltage  float64                    `Description:"Input voltage" Unit:"V"`
	OutputVoltage float64                    `Description:"Output voltage" Unit:"V"`
	OffReason     uint32                     `Description:"Off reason"`
}

func DecodeDcDcConverter(inp []byte) (ret DcDcConverter, err error) {
	if len(inp) < minLen(80) {
		err = ErrInputTooShort
		return
	}

	ret.DeviceState = orUnknown(veconst.DcDcConverterStateFactory.New(inp[0]), veconst.DcDcConverterStateUnavailable)

	ret.ChargerError = orUnknown(veconst.DcDcConverterErrorFactory.New(inp[1]), veconst.DcDcConverterErrorUnknown)

	if v := binary.LittleEndian.Uint16(inp[2:4]); v != 0xFFFF {
		ret.InputVoltage = float64(v) / 100
	} else {
		ret.InputVoltage = math.NaN()
	}
	if v := binary.LittleEndian.Uint16(inp[4:6]); v != 0x7FFF {
		ret.OutputVoltage = float64(int16(v)) / 100
	} else {
		ret.OutputVoltage = math.NaN()
	}

	ret.OffReason = binary.LittleEndian.Uint32(inp[6:10])

	return
}

func (r DcDcConverter) String() string {
	return fmt.Sprintf(
		`DeviceState   = %v
ChargerError  = %v
InputVoltage  = %.2f V
OutputVoltage = %.2f V
OffReason     = %v
`,
		r.DeviceState,
		r.ChargerError,
		r.InputVoltage,
		r.OutputVoltage,
		r.OffReason,
	)
}
