package veblerecord

import (
	"fmt"

	"github.com/koestler/go-victron/veconst"
)

// AC Charger
// Start bits | Start byte | Bit offset | Nr of bits | Meaning               | Units   | Range               | NA value
// 0          | 0          | 0          | 8          | Device state          |         | 0 .. 0xFE           | 0xFF
// 8          | 1          | 0          | 8          | Charger Error         |         | 0 .. 0xFE           | 0xFF
// 16         | 2          | 0          | 13         | Battery voltage 1     | 0.01V   | 0 .. 81.90 V        | 0x1FFF
// 29         | 3          | 5          | 11         | Battery current 1     | 0.1A    | 0 .. 204.6 A        | 0x7FF
// 40         | 5          | 0          | 13         | Battery voltage 2     | 0.01V   | 0 .. 81.90 V        | 0x1FFF
// 53         | 6          | 5          | 11         | Battery current 2     | 0.1A    | 0 .. 204.6 A        | 0x7FF
// 64         | 8          | 0          | 13         | Battery voltage 3     | 0.01V   | 0 .. 81.90 V        | 0x1FFF
// 77         | 9          | 5          | 11         | Battery current 3     | 0.1A    | 0 .. 204.6 A        | 0x7FF
// 88         | 11         | 0          | 7          | Temperature (-40 °C)  | 1°C     | -40 .. 86 °C        | 0x7F
// 95         | 11         | 7          | 9          | AC Current            | 0.1A    | 0 .. 51.0 A         | 0x1FF
//
// The datasheet marks the layout of this record as "still to be determined".

type AcCharger struct {
	DeviceState     veconst.SolarChargerState `Description:"Device state"`
	ChargerError    veconst.SolarChargerError `Description:"Charger error"`
	BatteryVoltage1 float64                   `Description:"Battery voltage 1" Unit:"V"`
	BatteryCurrent1 float64                   `Description:"Battery current 1" Unit:"A"`
	BatteryVoltage2 float64                   `Description:"Battery voltage 2" Unit:"V"`
	BatteryCurrent2 float64                   `Description:"Battery current 2" Unit:"A"`
	BatteryVoltage3 float64                   `Description:"Battery voltage 3" Unit:"V"`
	BatteryCurrent3 float64                   `Description:"Battery current 3" Unit:"A"`
	Temperature     float64                   `Description:"Temperature" Unit:"°C"`
	AcCurrent       float64                   `Description:"AC Current" Unit:"A"`
}

func DecodeAcCharger(inp []byte) (ret AcCharger, err error) {
	if len(inp) < minLen(104) {
		err = ErrInputTooShort
		return
	}

	ret.DeviceState = orUnknown(veconst.SolarChargerStateFactory.New(inp[0]), veconst.SolarChargerStateUnavailable)
	ret.ChargerError = orUnknown(veconst.SolarChargerErrorFactory.New(inp[1]), veconst.SolarChargerErrorUnknown)

	ret.BatteryVoltage1 = unsignedField(inp, 16, 13, 0.01)
	ret.BatteryCurrent1 = unsignedField(inp, 29, 11, 0.1)
	ret.BatteryVoltage2 = unsignedField(inp, 40, 13, 0.01)
	ret.BatteryCurrent2 = unsignedField(inp, 53, 11, 0.1)
	ret.BatteryVoltage3 = unsignedField(inp, 64, 13, 0.01)
	ret.BatteryCurrent3 = unsignedField(inp, 77, 11, 0.1)
	ret.Temperature = temperatureField(inp, 88)
	ret.AcCurrent = unsignedField(inp, 95, 9, 0.1)
	return
}

func (r AcCharger) String() string {
	return fmt.Sprintf(
		`DeviceState     = %v
ChargerError    = %v
BatteryVoltage1 = %.2f V
BatteryCurrent1 = %.1f A
BatteryVoltage2 = %.2f V
BatteryCurrent2 = %.1f A
BatteryVoltage3 = %.2f V
BatteryCurrent3 = %.1f A
Temperature     = %.0f °C
AcCurrent       = %.1f A
`,
		r.DeviceState,
		r.ChargerError,
		r.BatteryVoltage1,
		r.BatteryCurrent1,
		r.BatteryVoltage2,
		r.BatteryCurrent2,
		r.BatteryVoltage3,
		r.BatteryCurrent3,
		r.Temperature,
		r.AcCurrent,
	)
}
