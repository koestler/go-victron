package veregister

import (
	"errors"
	"maps"
	"slices"
	"testing"

	"github.com/koestler/go-victron/veconst"
)

func TestGetBleRegisterListByRecordType(t *testing.T) {
	t.Run("test record", func(t *testing.T) {
		rl, err := GetBleRegisterListByRecordType(veconst.BleTestRecord)
		if err != nil {
			t.Fatal(err)
		}

		expected := []string{
			"Number: category=Monitor, name=Temperature, description=Temperature, sort=100, address=0x0, static=false, writable=false, signed=true, factor=1, offset=0.000000, unit=°C",
			"Number: category=Product, name=Uptime, description=Device uptime, sort=205, address=0x0, static=false, writable=false, signed=false, factor=1, offset=0.000000, unit=s",
			"Number: category=Ble, name=Rssi, description=RSSI, sort=1000, address=0x0, static=false, writable=false, signed=true, factor=1, offset=0.000000, unit=dBm",
			"Number: category=Ble, name=ReceivedCount, description=Received count, sort=1001, address=0x0, static=false, writable=false, signed=false, factor=1, offset=0.000000, unit=",
			"Text: category=Ble, name=Address, description=Address, sort=1002, address=0x0, static=false, writable=false",
			"Text: category=Ble, name=Name, description=Name, sort=1003, address=0x0, static=false, writable=false",
		}

		var got []string
		for _, r := range rl.GetRegisters() {
			switch r := r.(type) {
			case NumberRegisterStruct:
				got = append(got, r.testString())
			case TextRegisterStruct:
				got = append(got, r.testString())
			}
		}
		if !slices.Equal(got, expected) {
			t.Errorf("got:\n%q\nexpected:\n%q", got, expected)
		}
	})

	t.Run("solar charger names and units are aligned to VE.Direct", func(t *testing.T) {
		checkBleRegisters(t, veconst.BleSolarCharger, map[string]string{
			"PanelPower":       "Essential/W",
			"ChargerCurrent":   "Essential/A",
			"ChargerVoltage":   "Essential/V",
			"YieldToday":       "Essential/kWh",
			"LoadCurrent":      "Essential/A",
			"State":            "Essential/",
			"ChargerErrorCode": "Generic/",
		})
	})

	t.Run("battery monitor names and units are aligned to VE.Direct", func(t *testing.T) {
		checkBleRegisters(t, veconst.BleBatteryMonitor, map[string]string{
			"CurrentHighRes":     "Essential/A",
			"MainVoltage":        "Essential/V",
			"SOC":                "Essential/%",
			"BatteryTemperature": "Essential/°C",
			"AuxVoltage":         "Monitor/V",
			"Consumed":           "Monitor/Ah",
			"TTG":                "Monitor/min",
			"MidPointVoltage":    "Monitor/V",
			"AlarmReason":        "Monitor/",
			"AuxMode":            "Monitor/",
		})
	})

	t.Run("all record types have a register list with unique names", func(t *testing.T) {
		for rt := veconst.BleTestRecord; rt <= veconst.BleDCEnergyMeter; rt++ {
			rl, err := GetBleRegisterListByRecordType(rt)
			if err != nil {
				t.Fatalf("record type 0x%02x: %v", uint8(rt), err)
			}
			seen := map[string]struct{}{}
			for _, r := range rl.GetRegisters() {
				if _, ok := seen[r.Name()]; ok {
					t.Errorf("record type 0x%02x: duplicate register %s", uint8(rt), r.Name())
				}
				seen[r.Name()] = struct{}{}
			}
		}
	})

	t.Run("unsupported record type", func(t *testing.T) {
		if _, err := GetBleRegisterListByRecordType(veconst.BleRecordType(0xff)); !errors.Is(err, ErrUnsupportedRecordType) {
			t.Errorf("expected ErrUnsupportedRecordType, got %v", err)
		}
	})
}

// checkBleRegisters checks that the list consists of the expected registers (name -> "category/unit")
// plus the common reception registers.
func checkBleRegisters(t *testing.T, recordType veconst.BleRecordType, expected map[string]string) {
	t.Helper()
	rl, err := GetBleRegisterListByRecordType(recordType)
	if err != nil {
		t.Fatal(err)
	}

	got := make(map[string]string)
	for _, r := range rl.GetRegisters() {
		unit := ""
		if n, ok := r.(NumberRegisterStruct); ok {
			unit = n.Unit()
		}
		got[r.Name()] = r.Category() + "/" + unit
	}
	for _, name := range []string{"Rssi", "ReceivedCount", "Address", "Name"} {
		if got[name] == "" {
			t.Errorf("common register %s missing", name)
		}
		delete(got, name)
	}
	if !maps.Equal(got, expected) {
		t.Errorf("got %v, expected %v", got, expected)
	}
}
