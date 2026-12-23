package veblerecord

import (
	"fmt"

	"github.com/koestler/go-victron/veconst"
)

// VE.Bus
// Start bits | Start byte | Bit offset | Nr of bits | Meaning               | Units   | Range               | NA value
// 0          | 0          | 0          | 8          | Device state          |         | 0 .. 0xFE           | 0xFF
// 8          | 1          | 0          | 8          | VE.Bus error          |         | 0 .. 0xFE           | 0xFF
// 16         | 2          | 0          | 16         | Battery current       | 0.1A    | -3276.8 .. 3276.6 A | 0x7FFF
// 32         | 4          | 0          | 14         | Battery voltage       | 0.01V   | 0 .. 163.83 V       | 0x3FFF
// 46         | 5          | 6          | 2          | Active AC in          |         | 0 .. 3              | 0x3
// 48         | 6          | 0          | 19         | Active AC in power    | 1W      | -262144 .. 262142 W | 0x3FFFF
// 67         | 8          | 3          | 19         | AC out power          | 1W      | -262144 .. 262142 W | 0x3FFFF
// 86         | 10         | 6          | 2          | Alarm                 |         | 0 .. 2              | 0x3
// 88         | 11         | 0          | 7          | Temperature (-40 °C)  | 1°C     | -40 .. 86 °C        | 0x7F
// 95         | 11         | 7          | 7          | SOC                   | 1%      | 0 .. 126 %          | 0x7F

type VeBus struct {
	DeviceState     veconst.InverterState      `Description:"Device state"`
	VeBusError      uint8                      `Description:"VE.Bus error"` // TODO: decode, VE.Bus errors have their own code space
	BatteryCurrent  float64                    `Description:"Battery current" Unit:"A"`
	BatteryVoltage  float64                    `Description:"Battery voltage" Unit:"V"`
	ActiveAcIn      veconst.MultiRsActiveInput `Description:"Active AC in"`
	ActiveAcInPower float64                    `Description:"Active AC in power" Unit:"W"`
	AcOutPower      float64                    `Description:"AC out power" Unit:"W"`
	Alarm           veconst.VeBusAlarm         `Description:"Alarm"`
	Temperature     float64                    `Description:"Temperature" Unit:"°C"`
	SOC             float64                    `Description:"State of charge" Unit:"%"`
}

func DecodeVeBus(inp []byte) (ret VeBus, err error) {
	if len(inp) < minLen(102) {
		err = ErrInputTooShort
		return
	}

	ret.DeviceState = veconst.InverterState(inp[0])
	ret.VeBusError = inp[1]
	ret.BatteryCurrent = signedField(inp, 16, 16, 0.1)
	ret.BatteryVoltage = unsignedField(inp, 32, 14, 0.01)
	ret.ActiveAcIn = veconst.MultiRsActiveInput(readBits(inp, 46, 2))
	ret.ActiveAcInPower = signedField(inp, 48, 19, 1)
	ret.AcOutPower = signedField(inp, 67, 19, 1)
	ret.Alarm = veconst.VeBusAlarm(readBits(inp, 86, 2))
	ret.Temperature = temperatureField(inp, 88)
	ret.SOC = unsignedField(inp, 95, 7, 1)
	return
}

func (r VeBus) String() string {
	return fmt.Sprintf(
		`DeviceState     = %v
VeBusError      = %v
BatteryCurrent  = %.1f A
BatteryVoltage  = %.2f V
ActiveAcIn      = %v
ActiveAcInPower = %.0f W
AcOutPower      = %.0f W
Alarm           = %v
Temperature     = %.0f °C
SOC             = %.0f %%
`,
		r.DeviceState,
		r.VeBusError,
		r.BatteryCurrent,
		r.BatteryVoltage,
		r.ActiveAcIn,
		r.ActiveAcInPower,
		r.AcOutPower,
		r.Alarm,
		r.Temperature,
		r.SOC,
	)
}
