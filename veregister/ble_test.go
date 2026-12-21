package veregister

import (
	"errors"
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

	t.Run("unsupported record type", func(t *testing.T) {
		if _, err := GetBleRegisterListByRecordType(veconst.BleRecordType(0xff)); !errors.Is(err, ErrUnsupportedRecordType) {
			t.Errorf("expected ErrUnsupportedRecordType, got %v", err)
		}
	})
}
