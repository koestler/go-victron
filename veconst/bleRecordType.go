package veconst

import "math"

type BleRecordType uint8

const (
	BleTestRecord          BleRecordType = 0x00
	BleSolarCharger        BleRecordType = 0x01
	BleBatteryMonitor      BleRecordType = 0x02
	BleInverter            BleRecordType = 0x03
	BleDCDCConverter       BleRecordType = 0x04
	BleSmartLithium        BleRecordType = 0x05
	BleInverterRS          BleRecordType = 0x06
	BleGXDevice            BleRecordType = 0x07
	BleACCharger           BleRecordType = 0x08
	BleSmartBatteryProtect BleRecordType = 0x09
	BleLynxSmartBMS        BleRecordType = 0x0a
	BleMultiRS             BleRecordType = 0x0b
	BleVEBus               BleRecordType = 0x0c
	BleDCEnergyMeter       BleRecordType = 0x0d
)

type BleRecordTypeFactoryType struct{}

var BleRecordTypeFactory BleRecordTypeFactoryType

func (BleRecordTypeFactoryType) New(v uint8) BleRecordType { return BleRecordType(v) }

func (BleRecordTypeFactoryType) NewEnum(v int) Enum {
	if v < 0 || v > math.MaxUint8 {
		return invalidEnum{v}
	}
	return BleRecordType(v)
}

func (f BleRecordTypeFactoryType) IntToStringMap() map[int]string { return intToStringMap(f) }

func (BleRecordTypeFactoryType) List() []BleRecordType {
	return []BleRecordType{
		BleTestRecord, BleSolarCharger, BleBatteryMonitor, BleInverter,
		BleDCDCConverter, BleSmartLithium, BleInverterRS, BleGXDevice,
		BleACCharger, BleSmartBatteryProtect, BleLynxSmartBMS, BleMultiRS,
		BleVEBus, BleDCEnergyMeter,
	}
}

func (rt BleRecordType) Idx() int {
	return int(rt)
}

func (rt BleRecordType) Valid() bool {
	switch rt {
	case BleTestRecord, BleSolarCharger, BleBatteryMonitor, BleInverter,
		BleDCDCConverter, BleSmartLithium, BleInverterRS, BleGXDevice,
		BleACCharger, BleSmartBatteryProtect, BleLynxSmartBMS, BleMultiRS,
		BleVEBus, BleDCEnergyMeter:
		return true
	}
	return false
}

func (rt BleRecordType) String() string {
	switch rt {
	case BleTestRecord:
		return "Test record"
	case BleSolarCharger:
		return "Solar charger"
	case BleBatteryMonitor:
		return "Battery monitor"
	case BleInverter:
		return "Inverter"
	case BleDCDCConverter:
		return "DC/DC converter"
	case BleSmartLithium:
		return "SmartLithium"
	case BleInverterRS:
		return "Inverter RS"
	case BleGXDevice:
		return "GX-Device"
	case BleACCharger:
		return "AC charger"
	case BleSmartBatteryProtect:
		return "Smart Battery Protect"
	case BleLynxSmartBMS:
		return "Lynx Smart BMS"
	case BleMultiRS:
		return "Multi RS"
	case BleVEBus:
		return "VE.Bus"
	case BleDCEnergyMeter:
		return "DC energy meter"
	}
	return ""
}

// MarshalText encodes the value as its name (see String), e.g. for JSON.
func (rt BleRecordType) MarshalText() ([]byte, error) {
	return []byte(rt.String()), nil
}
