package veblerecord

// Test record
// Start bits | Start byte | Bit offset | Nr of bits | Meaning               | Units   | Range               | NA value
// 0          | 0          | 0          | 30         | Uptime                | 1s      | 0 .. 34 years       | 0x3FFFFFFF
// 30         | 3          | 6          | 7          | Temperature (-40 °C)  | 1°C     | -40 .. 86 °C        | 0x7F
//
// The datasheet lists the NA value of the temperature as 0xFF, but the field is only 7 bits wide, so it is 0x7F.
// This record is used by software test applications.

type TestRecord struct {
	Uptime      float64 `Description:"Uptime" Unit:"s"`
	Temperature float64 `Description:"Temperature" Unit:"°C"`
}

func DecodeTestRecord(inp []byte) (ret TestRecord, err error) {
	if len(inp) < minLen(37) {
		err = ErrInputTooShort
		return
	}

	ret.Uptime = unsignedField(inp, 0, 30, 1)
	ret.Temperature = temperatureField(inp, 30)
	return
}

func (r TestRecord) NumberRegisters() []NumberRegister {
	return []NumberRegister{
		{
			Register: Register{
				name:        "Uptime",
				description: "Uptime",
			},
			value: r.Uptime,
			unit:  "s",
		},
		{
			Register: Register{
				name:        "Temperature",
				description: "Temperature",
			},
			value: r.Temperature,
			unit:  "°C",
		},
	}
}

func (r TestRecord) EnumRegisters() []EnumRegister {
	return []EnumRegister{}
}

func (r TestRecord) FieldListRegisters() []FieldListRegister {
	return []FieldListRegister{}
}
