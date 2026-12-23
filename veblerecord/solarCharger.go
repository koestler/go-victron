package veblerecord

import (
	"encoding/binary"
	"fmt"
	"math"

	"github.com/koestler/go-victron/veconst"
)

// Solar Charger
// Start bits | Nr of bits | Meaning               | Units   | Range               | NA value
// 0          | 8          | Device state          |         | 0 .. 0xFE           | 0xFF
// 8          | 8          | Charger error         |         | 0 .. 0xFE           | 0xFF
// 16         | 16         | Battery voltage       | 0.01V   | -327.68 .. 327.66 V | 0x7FFF
// 32         | 16         | Battery current       | 0.1A    | -3276.8 .. 3276.6 A | 0x7FFF
// 48         | 16         | Yield today           | 0.01kWh | 0 .. 655.34 kWh     | 0xFFFF
// 64         | 16         | PV power              | 1W      | 0 .. 65534 W        | 0xFFFF
// 80         | 9          | Load current          | 0.1A    | 0 .. 51.0 A         | 0x1FF

type SolarCharger struct {
	DeviceState    veconst.SolarChargerState `Description:"Device state"`
	ChargerError   veconst.SolarChargerError `Description:"Charger error"`
	BatteryVoltage float64                   `Description:"Battery voltage" Unit:"V"`
	BatteryCurrent float64                   `Description:"Battery current" Unit:"A"`
	YieldToday     float64                   `Description:"Yield today" Unit:"Wh"`
	PvPower        float64                   `Description:"PV power" Unit:"W"`
	LoadCurrent    float64                   `Description:"Load current" Unit:"A"`
}

func DecodeSolarCharger(inp []byte) (ret SolarCharger, err error) {
	if len(inp) < minLen(89) {
		err = ErrInputTooShort
		return
	}

	ret.DeviceState = orUnknown(veconst.SolarChargerStateFactory.New(inp[0]), veconst.SolarChargerStateUnavailable)
	ret.ChargerError = orUnknown(veconst.SolarChargerErrorFactory.New(inp[1]), veconst.SolarChargerErrorUnknown)

	if v := binary.LittleEndian.Uint16(inp[2:4]); v != 0x7FFF {
		ret.BatteryVoltage = float64(int16(v)) / 100
	} else {
		ret.BatteryVoltage = math.NaN()
	}
	if v := binary.LittleEndian.Uint16(inp[4:6]); v != 0x7FFF {
		ret.BatteryCurrent = float64(int16(v)) / 10
	} else {
		ret.BatteryCurrent = math.NaN()
	}
	if v := binary.LittleEndian.Uint16(inp[6:8]); v != 0xFFFF {
		ret.YieldToday = float64(v) * 10
	} else {
		ret.YieldToday = math.NaN()
	}
	if v := binary.LittleEndian.Uint16(inp[8:10]); v != 0xFFFF {
		ret.PvPower = float64(v)
	} else {
		ret.PvPower = math.NaN()
	}
	if v := binary.LittleEndian.Uint16([]byte{inp[10], inp[11]}) & 0x1FF; v != 0x1FF {
		ret.LoadCurrent = float64(v) / 10
	} else {
		ret.LoadCurrent = math.NaN()
	}

	return
}

func (r SolarCharger) String() string {
	return fmt.Sprintf(
		`DeviceState    = %v
ChargerError   = %v
BatteryVoltage = %.2f V
BatteryCurrent = %.1f A
YieldToday     = %.0f Wh
PvPower        = %.0f W
LoadCurrent    = %.1f A
`,
		r.DeviceState,
		r.ChargerError,
		r.BatteryVoltage,
		r.BatteryCurrent,
		r.YieldToday,
		r.PvPower,
		r.LoadCurrent,
	)
}
