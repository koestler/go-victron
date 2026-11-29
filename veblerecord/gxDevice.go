package veblerecord

// GX-Device
// Start bits | Start byte | Bit offset | Nr of bits | Meaning               | Units   | Range               | NA value
// 0          | 0          | 0          | 16         | Battery voltage       | 0.01V   | 0 .. 655.34 V       | 0xFFFF
// 16         | 2          | 0          | 20         | PV power              | 1W      | 0 .. 1 MW           | 0xFFFFF
// 36         | 4          | 4          | 7          | SOC                   | 1%      | 0 .. 100%           | 0x7F
// 43         | 5          | 3          | 21         | Battery power (signed)| 1W      | -1 .. 1 MW          | 0x0FFFFF
// 64         | 8          | 0          | 21         | DC power (signed)     | 1W      | -1 .. 1 MW          | 0x0FFFFF
//
// The datasheet marks the layout of this record as "still to be determined".

type GxDeviceRecord struct {
	BatteryVoltage float64 `Description:"Battery voltage" Unit:"V"`
	PvPower        float64 `Description:"Solar power" Unit:"W"`
	SOC            float64 `Description:"State of charge" Unit:"%"`
	BatteryPower   float64 `Description:"Battery power" Unit:"W"`
	DcPower        float64 `Description:"DC power" Unit:"W"`
}

func DecodeGxDevice(inp []byte) (ret GxDeviceRecord, err error) {
	if len(inp) < minLen(85) {
		err = ErrInputTooShort
		return
	}

	ret.BatteryVoltage = unsignedField(inp, 0, 16, 0.01)
	ret.PvPower = unsignedField(inp, 16, 20, 1)
	ret.SOC = unsignedField(inp, 36, 7, 1)
	ret.BatteryPower = signedField(inp, 43, 21, 1)
	ret.DcPower = signedField(inp, 64, 21, 1)
	return
}

func (r GxDeviceRecord) NumberRegisters() []NumberRegister {
	return []NumberRegister{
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
				name:        "PvPower",
				description: "Solar power",
			},
			value: r.PvPower,
			unit:  "W",
		},
		{
			Register: Register{
				name:        "SOC",
				description: "State of charge",
			},
			value: r.SOC,
			unit:  "%",
		},
		{
			Register: Register{
				name:        "BatteryPower",
				description: "Battery power",
			},
			value: r.BatteryPower,
			unit:  "W",
		},
		{
			Register: Register{
				name:        "DcPower",
				description: "DC power",
			},
			value: r.DcPower,
			unit:  "W",
		},
	}
}

func (r GxDeviceRecord) EnumRegisters() []EnumRegister {
	return []EnumRegister{}
}

func (r GxDeviceRecord) FieldListRegisters() []FieldListRegister {
	return []FieldListRegister{}
}
