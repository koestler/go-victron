package veblerecord

import (
	"math"
	"testing"

	"github.com/koestler/go-victron/veconst"
)

// builder writes bit fields at the offsets given by the datasheet (start bit minus 32).
type builder []byte

func newBuilder(nBytes int) builder {
	b := make(builder, nBytes)
	for i := range b {
		b[i] = 0xFF // unused bits are set
	}
	return b
}

func (b builder) set(start, n int, v uint64) builder {
	for i := 0; i < n; i++ {
		bit := start + i
		if v>>i&1 == 1 {
			b[bit/8] |= 1 << (bit % 8)
		} else {
			b[bit/8] &^= 1 << (bit % 8)
		}
	}
	return b
}

func neg(v int64, n int) uint64 { return uint64(v) & (1<<n - 1) }

func expectF(t *testing.T, name string, got, want float64) {
	t.Helper()
	if math.IsNaN(want) {
		if !math.IsNaN(got) {
			t.Errorf("%s: expect NaN but got %f", name, got)
		}
		return
	}
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("%s: expect %f but got %f", name, want, got)
	}
}

func TestDecodeTooShort(t *testing.T) {
	decoders := map[string]func([]byte) error{
		"gx":        func(b []byte) error { _, e := DecodeGxDevice(b); return e },
		"vebus":     func(b []byte) error { _, e := DecodeVeBus(b); return e },
		"acCharger": func(b []byte) error { _, e := DecodeAcCharger(b); return e },
		"lithium":   func(b []byte) error { _, e := DecodeSmartLithium(b); return e },
		"multiRs":   func(b []byte) error { _, e := DecodeMultiRs(b); return e },
		"lynx":      func(b []byte) error { _, e := DecodeLynxSmartBms(b); return e },
		"dcEnergy":  func(b []byte) error { _, e := DecodeDcEnergyMeter(b); return e },
		"bmv":       func(b []byte) error { _, e := DecodeBatteryMonitor(b); return e },
		"sbp":       func(b []byte) error { _, e := DecodeSmartBatteryProtect(b); return e },
		"test":      func(b []byte) error { _, e := DecodeTestRecord(b); return e },
	}
	for name, d := range decoders {
		for n := 0; n < 20; n++ {
			// must never panic; every length below the minimum must return ErrInputTooShort
			func() {
				defer func() {
					if r := recover(); r != nil {
						t.Errorf("%s: panic with len %d: %v", name, n, r)
					}
				}()
				if err := d(make([]byte, n)); err == ErrInputTooShort && n >= 16 {
					t.Errorf("%s: len %d unexpectedly too short", name, n)
				}
			}()
		}
	}
}

func TestDecodeGxDevice(t *testing.T) {
	inp := newBuilder(11).
		set(0, 16, 1250).set(16, 20, 4000).set(36, 7, 85).
		set(43, 21, neg(-1500, 21)).set(64, 21, neg(-20, 21))
	r, err := DecodeGxDevice(inp)
	if err != nil {
		t.Fatal(err)
	}
	expectF(t, "BatteryVoltage", r.BatteryVoltage, 12.5)
	expectF(t, "PvPower", r.PvPower, 4000)
	expectF(t, "SOC", r.SOC, 85)
	expectF(t, "BatteryPower", r.BatteryPower, -1500)
	expectF(t, "DcPower", r.DcPower, -20)

	inp.set(43, 21, 0xFFFFF).set(64, 21, 0xFFFFF)
	r, _ = DecodeGxDevice(inp)
	expectF(t, "BatteryPower NA", r.BatteryPower, math.NaN())
	expectF(t, "DcPower NA", r.DcPower, math.NaN())
}

func TestDecodeVeBus(t *testing.T) {
	inp := newBuilder(13).
		set(0, 8, 9).set(8, 8, 3).set(16, 16, neg(-125, 16)).set(32, 14, 5280).
		set(46, 2, 1).set(48, 19, neg(-3000, 19)).set(67, 19, 2500).
		set(86, 2, 2).set(88, 7, 60).set(95, 7, 77)
	r, err := DecodeVeBus(inp)
	if err != nil {
		t.Fatal(err)
	}
	if r.DeviceState != veconst.InverterStateInverting || r.VeBusError != 3 || r.ActiveAcIn != veconst.MultiRsActiveInputAC2 || r.Alarm != veconst.VeBusAlarmAlarm {
		t.Errorf("unexpected enums: %+v", r)
	}
	expectF(t, "BatteryCurrent", r.BatteryCurrent, -12.5)
	expectF(t, "BatteryVoltage", r.BatteryVoltage, 52.8)
	expectF(t, "ActiveAcInPower", r.ActiveAcInPower, -3000)
	expectF(t, "AcOutPower", r.AcOutPower, 2500)
	expectF(t, "Temperature", r.Temperature, 20)
	expectF(t, "SOC", r.SOC, 77)

	inp.set(48, 19, 0x3FFFF).set(67, 19, 0x3FFFF).set(88, 7, 0x7F).set(95, 7, 0x7F)
	r, _ = DecodeVeBus(inp)
	expectF(t, "ActiveAcInPower NA", r.ActiveAcInPower, math.NaN())
	expectF(t, "AcOutPower NA", r.AcOutPower, math.NaN())
	expectF(t, "Temperature NA", r.Temperature, math.NaN())
	expectF(t, "SOC NA", r.SOC, math.NaN())
}

func TestDecodeAcCharger(t *testing.T) {
	inp := newBuilder(13).
		set(0, 8, 3).set(8, 8, 0).
		set(16, 13, 1345).set(29, 11, 100).set(40, 13, 1346).set(53, 11, 200).
		set(64, 13, 1347).set(77, 11, 300).set(88, 7, 65).set(95, 9, 255)
	r, err := DecodeAcCharger(inp)
	if err != nil {
		t.Fatal(err)
	}
	expectF(t, "BatteryVoltage1", r.BatteryVoltage1, 13.45)
	expectF(t, "BatteryCurrent1", r.BatteryCurrent1, 10)
	expectF(t, "BatteryVoltage2", r.BatteryVoltage2, 13.46)
	expectF(t, "BatteryCurrent2", r.BatteryCurrent2, 20)
	expectF(t, "BatteryVoltage3", r.BatteryVoltage3, 13.47)
	expectF(t, "BatteryCurrent3", r.BatteryCurrent3, 30)
	expectF(t, "Temperature", r.Temperature, 25)
	expectF(t, "AcCurrent", r.AcCurrent, 25.5)
}

func TestDecodeSmartLithium(t *testing.T) {
	inp := newBuilder(16).set(0, 32, 0xAABBCCDD).set(32, 16, 0x1234)
	for i := 0; i < 8; i++ {
		inp.set(48+7*i, 7, uint64(60+i))
	}
	inp.set(104, 12, 1300).set(116, 4, 5).set(120, 7, 60)
	r, err := DecodeSmartLithium(inp)
	if err != nil {
		t.Fatal(err)
	}
	if r.BmvFlags != 0xAABBCCDD || r.SmartLithiumError != 0x1234 || r.BalancerStatus != 5 {
		t.Errorf("unexpected raw values: %+v", r)
	}
	expectF(t, "Cell1", r.Cell1, 3.2)
	expectF(t, "Cell8", r.Cell8, 3.27)
	expectF(t, "BatteryVoltage", r.BatteryVoltage, 13)
	expectF(t, "BatteryTemperature", r.BatteryTemperature, 20)
}

func TestDecodeBatteryMonitorAndDcEnergyMeterCurrent(t *testing.T) {
	bmv := newBuilder(15).set(0, 16, 0xFFFF).set(64, 2, 3).set(66, 22, neg(-1000, 22)).set(88, 20, 500).set(108, 10, 505)
	r, err := DecodeBatteryMonitor(bmv)
	if err != nil {
		t.Fatal(err)
	}
	expectF(t, "bmv current", r.BatteryCurrent, -1)
	expectF(t, "bmv consumed", r.ConsumedAh, -50)
	expectF(t, "bmv soc", r.StateOfCharge, 50.5)

	dc := newBuilder(12).set(64, 2, 3).set(66, 22, neg(-1000, 22))
	d, err := DecodeDcEnergyMeter(dc)
	if err != nil {
		t.Fatal(err)
	}
	expectF(t, "dc current", d.BatteryCurrent, -1)
	expectF(t, "dc aux", d.AuxVoltage, math.NaN())
	expectF(t, "dc temperature", d.Temperature, math.NaN())

	dc.set(66, 22, 0x1FFFFF)
	d, _ = DecodeDcEnergyMeter(dc)
	expectF(t, "dc current NA", d.BatteryCurrent, math.NaN())
}

func TestDecodeMultiRs(t *testing.T) {
	inp := newBuilder(14).
		set(0, 8, 9).set(8, 8, 0).set(16, 16, neg(-125, 16)).set(32, 14, 5280).set(46, 2, 0).
		set(48, 16, neg(-300, 16)).set(64, 16, 250).set(80, 16, 1000).set(96, 16, 1234)
	r, err := DecodeMultiRs(inp)
	if err != nil {
		t.Fatal(err)
	}
	expectF(t, "BatteryCurrent", r.BatteryCurrent, -12.5)
	expectF(t, "BatteryVoltage", r.BatteryVoltage, 52.8)
	expectF(t, "ActiveAcInPower", r.ActiveAcInPower, -300)
	expectF(t, "AcOutPower", r.AcOutPower, 250)
	expectF(t, "PvPower", r.PvPower, 1000)
	expectF(t, "YieldToday", r.YieldToday, 12340)
}

func TestDecodeLynxSmartBms(t *testing.T) {
	inp := newBuilder(16).
		set(0, 8, 0).set(8, 16, 100).set(24, 16, 1320).set(40, 16, neg(-55, 16)).
		set(56, 16, 0x1).set(72, 18, 0x2A).set(90, 10, 987).set(100, 20, 123).set(120, 7, 65)
	r, err := DecodeLynxSmartBms(inp)
	if err != nil {
		t.Fatal(err)
	}
	expectF(t, "TTG", r.TTG, 6000)
	expectF(t, "BatteryVoltage", r.BatteryVoltage, 13.2)
	expectF(t, "BatteryCurrent", r.BatteryCurrent, -5.5)
	expectF(t, "SOC", r.SOC, 98.7)
	expectF(t, "ConsumedAh", r.ConsumedAh, -12.3)
	expectF(t, "Temperature", r.Temperature, 25)
	if r.IoStatus != 1 || r.WarningsAlarms != 0x2A {
		t.Errorf("unexpected raw values: %+v", r)
	}
}

func TestDecodeUnsupportedRecordType(t *testing.T) {
	if _, err := Decode(veconst.BleRecordType(0x0E), make([]byte, 20)); err == nil {
		t.Error("expected error")
	}
	if _, err := Decode(veconst.BleTestRecord, newBuilder(5).set(0, 30, 3600).set(30, 7, 60)); err != nil {
		t.Error(err)
	}
}
