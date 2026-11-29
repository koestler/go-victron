package veblerecord

import (
	"math"
)

// SmartLithium
// Start bits | Start byte | Bit offset | Nr of bits | Meaning               | Units   | Range               | NA value
// 0          | 0          | 0          | 32         | BMS flags             |         | 0 .. 0xFFFFFFFF     |
// 32         | 4          | 0          | 16         | SmartLithium error    |         | 0 .. 0xFFFF         |
// 48         | 6          | 0          | 7          | Cell 1 (+2.60 V)      | 0.01 V  | 2.60 .. 3.86 V      | 0x7F
// 55         | 6          | 7          | 7          | Cell 2 (+2.60 V)      | 0.01 V  | 2.60 .. 3.86 V      | 0x7F
// 62         | 7          | 6          | 7          | Cell 3 (+2.60 V)      | 0.01 V  | 2.60 .. 3.86 V      | 0x7F
// 69         | 8          | 5          | 7          | Cell 4 (+2.60 V)      | 0.01 V  | 2.60 .. 3.86 V      | 0x7F
// 76         | 9          | 4          | 7          | Cell 5 (+2.60 V)      | 0.01 V  | 2.60 .. 3.86 V      | 0x7F
// 83         | 10         | 3          | 7          | Cell 6 (+2.60 V)      | 0.01 V  | 2.60 .. 3.86 V      | 0x7F
// 90         | 11         | 2          | 7          | Cell 7 (+2.60 V)      | 0.01 V  | 2.60 .. 3.86 V      | 0x7F
// 97         | 12         | 1          | 7          | Cell 8 (+2.60 V)      | 0.01 V  | 2.60 .. 3.86 V      | 0x7F
// 104        | 13         | 0          | 12         | Battery voltage       | 0.01 V  | 0 .. 40.94 V        | 0x0FFF
// 116        | 14         | 4          | 4          | Balancer status       |         | 0 .. 15             | 0x0F
// 120        | 15         | 0          | 7          | Temperature (-40 °C)  | 1 °C    | -40 .. 86 °C        | 0x7F
//
// The datasheet lists the NA value of the cells as 0xFF, but the field is only 7 bits wide, so it is 0x7F.

type SmartLithiumRecord struct {
	BmvFlags           uint32  `Description:"BMV flags"`          // TODO: decode flags (no doc found)
	SmartLithiumError  uint16  `Description:"SmartLithium error"` // TODO: decode error (no doc found)
	Cell1              float64 `Description:"Cell 1 voltage" Unit:"V"`
	Cell2              float64 `Description:"Cell 2 voltage" Unit:"V"`
	Cell3              float64 `Description:"Cell 3 voltage" Unit:"V"`
	Cell4              float64 `Description:"Cell 4 voltage" Unit:"V"`
	Cell5              float64 `Description:"Cell 5 voltage" Unit:"V"`
	Cell6              float64 `Description:"Cell 6 voltage" Unit:"V"`
	Cell7              float64 `Description:"Cell 7 voltage" Unit:"V"`
	Cell8              float64 `Description:"Cell 8 voltage" Unit:"V"`
	BatteryVoltage     float64 `Description:"Battery voltage" Unit:"V"`
	BalancerStatus     uint8   `Description:"Balancer status"`
	BatteryTemperature float64 `Description:"Battery temperature" Unit:"°C"`
}

func DecodeSmartLithium(inp []byte) (ret SmartLithiumRecord, err error) {
	if len(inp) < minLen(127) {
		err = ErrInputTooShort
		return
	}

	ret.BmvFlags = uint32(readBits(inp, 0, 32))
	ret.SmartLithiumError = uint16(readBits(inp, 32, 16))

	ret.Cell1 = decodeCellVoltage(inp, 48)
	ret.Cell2 = decodeCellVoltage(inp, 55)
	ret.Cell3 = decodeCellVoltage(inp, 62)
	ret.Cell4 = decodeCellVoltage(inp, 69)
	ret.Cell5 = decodeCellVoltage(inp, 76)
	ret.Cell6 = decodeCellVoltage(inp, 83)
	ret.Cell7 = decodeCellVoltage(inp, 90)
	ret.Cell8 = decodeCellVoltage(inp, 97)

	ret.BatteryVoltage = unsignedField(inp, 104, 12, 0.01)
	ret.BalancerStatus = uint8(readBits(inp, 116, 4))
	ret.BatteryTemperature = temperatureField(inp, 120)

	return
}

// decodeCellVoltage decodes a 7 bit cell voltage: 0x00 means <= 2.60V, 0x7E means >= 3.86V, 0x7F is not available.
func decodeCellVoltage(inp []byte, start int) float64 {
	if v := readBits(inp, start, 7); v != 0x7F {
		return float64(v)/100 + 2.6
	}
	return math.NaN()
}

func (r SmartLithiumRecord) NumberRegisters() []NumberRegister {
	return []NumberRegister{
		{
			Register: Register{
				name:        "BmvFlags",
				description: "BMV flags",
			},
			value: float64(r.BmvFlags),
		},
		{
			Register: Register{
				name:        "SmartLithiumError",
				description: "SmartLithium error",
			},
			value: float64(r.SmartLithiumError),
		},
		{
			Register: Register{
				name:        "Cell1",
				description: "Cell 1 voltage",
			},
			value: r.Cell1,
			unit:  "V",
		},
		{
			Register: Register{
				name:        "Cell2",
				description: "Cell 2 voltage",
			},
			value: r.Cell2,
			unit:  "V",
		},
		{
			Register: Register{
				name:        "Cell3",
				description: "Cell 3 voltage",
			},
			value: r.Cell3,
			unit:  "V",
		},
		{
			Register: Register{
				name:        "Cell4",
				description: "Cell 4 voltage",
			},
			value: r.Cell4,
			unit:  "V",
		},
		{
			Register: Register{
				name:        "Cell5",
				description: "Cell 5 voltage",
			},
			value: r.Cell5,
			unit:  "V",
		},
		{
			Register: Register{
				name:        "Cell6",
				description: "Cell 6 voltage",
			},
			value: r.Cell6,
			unit:  "V",
		},
		{
			Register: Register{
				name:        "Cell7",
				description: "Cell 7 voltage",
			},
			value: r.Cell7,
			unit:  "V",
		},
		{
			Register: Register{
				name:        "Cell8",
				description: "Cell 8 voltage",
			},
			value: r.Cell8,
			unit:  "V",
		},
		{
			Register: Register{
				name:        "BatteryVoltage",
				description: "Battery voltage",
			},
			value: r.BatteryVoltage,
			unit:  "V",
		},
		{
			Register: Register{
				name:        "BalancerStatus",
				description: "Balancer status",
			},
			value: float64(r.BalancerStatus),
		},
		{
			Register: Register{
				name:        "BatteryTemperature",
				description: "Battery temperature",
			},
			value: r.BatteryTemperature,
			unit:  "°C",
		},
	}
}

func (r SmartLithiumRecord) EnumRegisters() []EnumRegister {
	return []EnumRegister{}
}

func (r SmartLithiumRecord) FieldListRegisters() []FieldListRegister {
	return []FieldListRegister{}
}
