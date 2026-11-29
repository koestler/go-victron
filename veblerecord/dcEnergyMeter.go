package veblerecord

import (
	"github.com/koestler/go-victron/veconst"
	"math"
)

// DC Energy Meter
// Start bits | Start byte | Bit offset | Nr of bits | Meaning               | Units   | Range               | NA value
// 0          | 0          | 0          | 16         | BMV monitor mode      |         | -32768 .. 32767     |
// 16         | 2          | 0          | 16         | Battery voltage       | 0.01V   | -327.68 .. 327.66 V | 0x7FFF
// 32         | 4          | 0          | 16         | Alarm reason          |         | 0 .. 0xFFFF         |
// 48         | 6          | 0          | 16         | Aux voltage           | 0.01V   | -327.68 .. 327.64 V |
// 48         | 6          | 0          | 16         | Temperature           | 0.01K   | 0 .. 655.34 K       |
// 64         | 8          | 0          | 2          | Aux input             |         | 0 .. 3              | 0x03
// 66         | 8          | 2          | 22         | Battery current       | 0.001A  | -4194 .. 4194 A     | 0x3FFFFF (datasheet), 0x1FFFFF (sent by devices)
//
// The battery current is a signed (two's complement) 22 bit value.
// The aux input is 0 = aux voltage, 2 = temperature, 3 = none. AuxVoltage and Temperature are NaN if not applicable.

type DcEnergyMeterRecord struct {
	BmvMonitorMode int16                        `Description:"BMV monitor mode"` // TODO: decode
	BatteryVoltage float64                      `Description:"Battery voltage" Unit:"V"`
	AlarmReason    uint16                       `Description:"Alarm reason"` // TODO: decode
	AuxVoltage     float64                      `Description:"Aux voltage" Unit:"V"`
	Temperature    float64                      `Description:"Temperature" Unit:"K"`
	AuxMode        veconst.DcEnergyMeterAuxMode `Description:"Aux mode"`
	BatteryCurrent float64                      `Description:"Battery current" Unit:"A"`
}

func DecodeDcEnergyMeter(inp []byte) (ret DcEnergyMeterRecord, err error) {
	if len(inp) < minLen(88) {
		err = ErrInputTooShort
		return
	}

	ret.BmvMonitorMode = int16(readBits(inp, 0, 16))
	ret.BatteryVoltage = signedField(inp, 16, 16, 0.01)
	ret.AlarmReason = uint16(readBits(inp, 32, 16))

	ret.AuxMode = veconst.DcEnergyMeterAuxMode(readBits(inp, 64, 2))
	ret.AuxVoltage = math.NaN()
	ret.Temperature = math.NaN()
	switch ret.AuxMode {
	case veconst.DcEnergyMeterAuxModeAuxVoltage:
		ret.AuxVoltage = signedField(inp, 48, 16, 0.01)
	case veconst.DcEnergyMeterAuxModeTemperature:
		if v := readBits(inp, 48, 16); v != 0xFFFF {
			ret.Temperature = float64(v) / 100
		}
	}

	ret.BatteryCurrent = signedField(inp, 66, 22, 0.001, 0x3FFFFF)

	return
}

func (r DcEnergyMeterRecord) NumberRegisters() []NumberRegister {
	return []NumberRegister{
		{
			Register: Register{
				name:        "BmvMonitorMode",
				description: "BMV monitor mode",
			},
			value: float64(r.BmvMonitorMode),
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
				name:        "Temperature",
				description: "Temperature",
			},
			value: r.Temperature,
			unit:  "K",
		},
		{
			Register: Register{
				name:        "BatteryCurrent",
				description: "Battery current",
			},
			value: r.BatteryCurrent,
			unit:  "A",
		},
	}
}

func (r DcEnergyMeterRecord) EnumRegisters() []EnumRegister {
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

func (r DcEnergyMeterRecord) FieldListRegisters() []FieldListRegister {
	return []FieldListRegister{}
}
