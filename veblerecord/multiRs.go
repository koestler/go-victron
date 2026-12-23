package veblerecord

import (
	"fmt"

	"github.com/koestler/go-victron/veconst"
)

// Multi RS
// Start bits | Start byte | Bit offset | Nr of bits | Meaning               | Units   | Range               | NA value
// 0          | 0          | 0          | 8          | Device state          |         | 0 .. 0xFE           | 0xFF
// 8          | 1          | 0          | 8          | Charger error         |         | 0 .. 0xFE           | 0xFF
// 16         | 2          | 0          | 16         | Battery current       | 0.1A    | -3276.8 .. 3276.6 A | 0x7FFF
// 32         | 4          | 0          | 14         | Battery voltage       | 0.01V   | 0 .. 163.83 V       | 0x3FFF
// 46         | 5          | 6          | 2          | Active AC in          |         | 0 .. 3              | 0x3
// 48         | 6          | 0          | 16         | Active AC in power    | 1W      | -32768 .. 32766 W   | 0x7FFF
// 64         | 8          | 0          | 16         | AC out power          | 1W      | -32768 .. 32766 W   | 0x7FFF
// 80         | 10         | 0          | 16         | PV power              | 1W      | 0 .. 65534 W        | 0xFFFF
// 96         | 12         | 0          | 16         | Yield today           | 0.01kWh | 0 .. 655.34 kWh     | 0xFFFF

type MultiRs struct {
	DeviceState     veconst.InverterState      `Description:"Device state"`
	ChargerError    veconst.SolarChargerError  `Description:"Charger error"`
	BatteryCurrent  float64                    `Description:"Battery current" Unit:"A"`
	BatteryVoltage  float64                    `Description:"Battery voltage" Unit:"V"`
	ActiveAcIn      veconst.MultiRsActiveInput `Description:"Active AC in"`
	ActiveAcInPower float64                    `Description:"Active AC in power" Unit:"W"`
	AcOutPower      float64                    `Description:"AC out power" Unit:"W"`
	PvPower         float64                    `Description:"PV power" Unit:"W"`
	YieldToday      float64                    `Description:"Yield today" Unit:"Wh"`
}

func DecodeMultiRs(inp []byte) (ret MultiRs, err error) {
	if len(inp) < minLen(112) {
		err = ErrInputTooShort
		return
	}

	ret.DeviceState = orUnknown(veconst.InverterStateFactory.New(inp[0]), veconst.InverterStateUnavailable)

	ret.ChargerError = orUnknown(veconst.SolarChargerErrorFactory.New(inp[1]), veconst.SolarChargerErrorUnknown)

	ret.BatteryCurrent = signedField(inp, 16, 16, 0.1)
	ret.BatteryVoltage = unsignedField(inp, 32, 14, 0.01)
	ret.ActiveAcIn = veconst.MultiRsActiveInput(readBits(inp, 46, 2))
	ret.ActiveAcInPower = signedField(inp, 48, 16, 1)
	ret.AcOutPower = signedField(inp, 64, 16, 1)
	ret.PvPower = unsignedField(inp, 80, 16, 1)
	ret.YieldToday = unsignedField(inp, 96, 16, 10)

	return
}

func (r MultiRs) String() string {
	return fmt.Sprintf(
		`DeviceState     = %v
ChargerError    = %v
BatteryCurrent  = %.1f A
BatteryVoltage  = %.2f V
ActiveAcIn      = %v
ActiveAcInPower = %.0f W
AcOutPower      = %.0f W
PvPower         = %.0f W
YieldToday      = %.0f Wh
`,
		r.DeviceState,
		r.ChargerError,
		r.BatteryCurrent,
		r.BatteryVoltage,
		r.ActiveAcIn,
		r.ActiveAcInPower,
		r.AcOutPower,
		r.PvPower,
		r.YieldToday,
	)
}
