package veblerecord

import (
	"fmt"
	"math"

	"github.com/koestler/go-victron/veconst"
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

type BatteryMonitor struct {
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

func DecodeBatteryMonitor(inp []byte) (ret BatteryMonitor, err error) {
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

func (r BatteryMonitor) String() string {
	return fmt.Sprintf(
		`TTG            = %.0f s
BatteryVoltage = %.2f V
AlarmReason    = %v
AuxVoltage     = %.2f V
MidVoltage     = %.2f V
Temperature    = %.2f °C
AuxMode        = %v
BatteryCurrent = %.3f A
ConsumedAh     = %.1f Ah
StateOfCharge  = %.1f %%
`,
		r.TTG,
		r.BatteryVoltage,
		r.AlarmReason,
		r.AuxVoltage,
		r.MidVoltage,
		r.Temperature,
		r.AuxMode,
		r.BatteryCurrent,
		r.ConsumedAh,
		r.StateOfCharge,
	)
}
