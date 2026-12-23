package veblerecord

import (
	"encoding/json/v2"
	"math"
	"testing"

	"github.com/koestler/go-victron/veconst"
)

func TestJSONOptions(t *testing.T) {
	r := SolarCharger{
		DeviceState:    veconst.SolarChargerStateBulkCharging,
		ChargerError:   veconst.SolarChargerErrorNoError,
		BatteryVoltage: 13.5,
		BatteryCurrent: math.NaN(),
		YieldToday:     math.Inf(1),
		LoadCurrent:    math.Inf(-1),
	}
	b, err := json.Marshal(r, JSONOptions)
	if err != nil {
		t.Fatal(err)
	}
	expect := `{"DeviceState":"Bulk Charging","ChargerError":"No error","BatteryVoltage":13.5,"BatteryCurrent":null,` +
		`"YieldToday":null,"PvPower":0,"LoadCurrent":null}`
	if got := string(b); got != expect {
		t.Errorf("expected %s, got %s", expect, got)
	}
}
