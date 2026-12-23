package veblerecord

import (
	"fmt"
	"math"

	"github.com/koestler/go-victron/veconst"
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

type DcEnergyMeter struct {
	BmvMonitorMode int16                        `Description:"BMV monitor mode"` // TODO: decode
	BatteryVoltage float64                      `Description:"Battery voltage" Unit:"V"`
	AlarmReason    uint16                       `Description:"Alarm reason"` // TODO: decode
	AuxVoltage     float64                      `Description:"Aux voltage" Unit:"V"`
	Temperature    float64                      `Description:"Temperature" Unit:"K"`
	AuxMode        veconst.DcEnergyMeterAuxMode `Description:"Aux mode"`
	BatteryCurrent float64                      `Description:"Battery current" Unit:"A"`
}

func DecodeDcEnergyMeter(inp []byte) (ret DcEnergyMeter, err error) {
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

func (r DcEnergyMeter) String() string {
	return fmt.Sprintf(
		`BmvMonitorMode = %v
BatteryVoltage = %.2f V
AlarmReason    = %v
AuxVoltage     = %.2f V
Temperature    = %.2f K
AuxMode        = %v
BatteryCurrent = %.3f A
`,
		r.BmvMonitorMode,
		r.BatteryVoltage,
		r.AlarmReason,
		r.AuxVoltage,
		r.Temperature,
		r.AuxMode,
		r.BatteryCurrent,
	)
}
