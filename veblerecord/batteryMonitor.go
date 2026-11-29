package veblerecord

import (
	"github.com/koestler/go-victron/veconst"
	"math"
)

// Battery Monitor
// Start bits | Start byte | Bit offset | Nr of bits | Meaning               | Units   | Range               | NA value
// 0          | 0          | 0          | 16         | TTG                   | 1m      | 0 .. 45.5 d         | 0xFFFF
// 16         | 2          | 0          | 16         | Battery voltage       | 0.01V   | -327.68 .. 327.66 V | 0x7FFF
// 32         | 4          | 0          | 16         | Alarm reason          |         | 0 .. 0xFFFF         | -
// 48         | 6          | 0          | 16         | Aux voltage           | 0.01V   | -327.68 .. 327.66 V | -
// 48         | 6          | 0          | 16         | Mid voltage           | 0.01V   | 0 .. 655.34 V       | -
// 48         | 6          | 0          | 16         | Temperature           | 0.01K   | 0 .. 655.34 K       | -
// 64         | 8          | 0          | 2          | Aux input             |         | 0 .. 3              | 0x3
// 66         | 8          | 2          | 22         | Battery current       | 0.001A  | -4194 .. 4194 A     | 0x3FFFFF (datasheet), 0x1FFFFF (sent by devices)
// 88         | 11         | 0          | 20         | Consumed Ah (negated) | 0.1Ah   | -104.857 .. 0 Ah    | 0xFFFFF
// 108        | 13         | 4          | 10         | State of charge       | 0.1%    | 0 .. 100%           | 0x3FF
//
// The battery current is a signed (two's complement) 22 bit value.

type BatteryMonitorRecord struct {
	TTG            float64            `Description:"Time to go" Unit:"s"`
	BatteryVoltage float64            `Description:"Battery voltage" Unit:"V"`
	AlarmReason    uint16             `Description:"Alarm reason"`
	AuxVoltage     float64            `Description:"Aux voltage" Unit:"V"`
	MidVoltage     float64            `Description:"Mid voltage" Unit:"V"`
	Temperature    float64            `Description:"Temperature" Unit:"°C"`
	AuxMode        veconst.BmvAuxMode `Description:"Aux mode"`
	BatteryCurrent float64            `Description:"Battery current" Unit:"A"`
	ConsumedAh     float64            `Description:"Consumed Ah" Unit:"Ah"`
	StateOfCharge  float64            `Description:"State of charge" Unit:"%"`
}

func DecodeBatteryMonitor(inp []byte) (ret BatteryMonitorRecord, err error) {
	if len(inp) < minLen(118) {
		err = ErrInputTooShort
		return
	}

	if v := readBits(inp, 0, 16); v != 0xFFFF {
		ret.TTG = float64(v) * 60
	} else {
		ret.TTG = math.NaN()
	}

	ret.BatteryVoltage = signedField(inp, 16, 16, 0.01)
	ret.AlarmReason = uint16(readBits(inp, 32, 16))

	ret.AuxMode = veconst.BmvAuxMode(readBits(inp, 64, 2))
	ret.AuxVoltage = math.NaN()
	ret.MidVoltage = math.NaN()
	ret.Temperature = math.NaN()

	switch ret.AuxMode {
	case veconst.BmvAuxModeStarterVoltage:
		ret.AuxVoltage = signedField(inp, 48, 16, 0.01)
	case veconst.BmvAuxModeMidpointVoltage:
		ret.MidVoltage = unsignedField(inp, 48, 16, 0.01)
	case veconst.BmvAuxModeTemperature:
		if v := readBits(inp, 48, 16); v != 0xFFFF {
			ret.Temperature = float64(v)/100 - 273.15
		}
	}

	ret.BatteryCurrent = signedField(inp, 66, 22, 0.001, 0x3FFFFF)

	if v := readBits(inp, 88, 20); v != 0xFFFFF {
		ret.ConsumedAh = -float64(v) / 10
	} else {
		ret.ConsumedAh = math.NaN()
	}

	ret.StateOfCharge = unsignedField(inp, 108, 10, 0.1)

	return
}

func (r BatteryMonitorRecord) NumberRegisters() []NumberRegister {
	return []NumberRegister{
		{
			Register: Register{
				name:        "TTG",
				description: "Time to go",
			},
			value: r.TTG,
			unit:  "s",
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
				name:        "AlarmReason",
				description: "Alarm reason",
			},
			value: float64(r.AlarmReason),
		},
		{
			Register: Register{
				name:        "AuxVoltage",
				description: "Aux voltage",
			},
			value: r.AuxVoltage,
			unit:  "V",
		},
		{
			Register: Register{
				name:        "MidVoltage",
				description: "Mid voltage",
			},
			value: r.MidVoltage,
			unit:  "V",
		},
		{
			Register: Register{
				name:        "Temperature",
				description: "Temperature",
			},
			value: r.Temperature,
			unit:  "°C",
		},
		{
			Register: Register{
				name:        "BatteryCurrent",
				description: "Battery current",
			},
			value: r.BatteryCurrent,
			unit:  "A",
		},
		{
			Register: Register{
				name:        "ConsumedAh",
				description: "Consumed Ah",
			},
			value: r.ConsumedAh,
			unit:  "Ah",
		},
		{
			Register: Register{
				name:        "StateOfCharge",
				description: "State of charge",
			},
			value: r.StateOfCharge,
			unit:  "%",
		},
	}
}

func (r BatteryMonitorRecord) EnumRegisters() []EnumRegister {
	return []EnumRegister{
		{
			Register: Register{
				name:        "AuxMode",
				description: "Aux mode",
			},
			value: r.AuxMode,
		},
	}
}

func (r BatteryMonitorRecord) FieldListRegisters() []FieldListRegister {
	return []FieldListRegister{}
}
