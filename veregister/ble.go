package veregister

import (
	"fmt"

	"github.com/koestler/go-victron/veconst"
)

var ErrUnsupportedRecordType = fmt.Errorf("unsupported BLE record type")

// GetBleRegisterListByRecordType returns the registers delivered by Victron devices in Instant Readout advertisements.
// The set is fixed per record type; the Address() of all BLE registers is 0.
// For number registers, Factor() and Offset() convert the unit of the veblerecord field into the register unit:
// registerValue = fieldValue / Factor() + Offset().
func GetBleRegisterListByRecordType(recordType veconst.BleRecordType) (rl RegisterList, err error) {
	rl = NewRegisterList()

	switch recordType {
	case veconst.BleTestRecord:
		AppendBleTestRecord(&rl)
	case veconst.BleSolarCharger:
		AppendBleSolarCharger(&rl)
	case veconst.BleBatteryMonitor:
		AppendBleBatteryMonitor(&rl)
	case veconst.BleInverter:
		AppendBleInverter(&rl)
	case veconst.BleDCDCConverter:
		AppendBleDcDcConverter(&rl)
	case veconst.BleSmartLithium:
		AppendBleSmartLithium(&rl)
	case veconst.BleInverterRS:
		AppendBleInverterRs(&rl)
	case veconst.BleGXDevice:
		AppendBleGxDevice(&rl)
	case veconst.BleACCharger:
		AppendBleAcCharger(&rl)
	case veconst.BleSmartBatteryProtect:
		AppendBleSmartBatteryProtect(&rl)
	case veconst.BleLynxSmartBMS:
		AppendBleLynxSmartBms(&rl)
	case veconst.BleMultiRS:
		AppendBleMultiRs(&rl)
	case veconst.BleVEBus:
		AppendBleVeBus(&rl)
	case veconst.BleDCEnergyMeter:
		AppendBleDcEnergyMeter(&rl)
	default:
		return rl, fmt.Errorf("%w: 0x%02x", ErrUnsupportedRecordType, uint8(recordType))
	}

	AppendBleReception(&rl)
	return
}

// AppendBleReception appends the registers that describe the reception of an advertisement.
func AppendBleReception(rl *RegisterList) {
	rl.AppendNumberRegisterStruct(
		newNumberRegisterStruct(
			"Ble",
			"Rssi",
			"RSSI",
			1000,
			0,
			false,
			false,
			true,
			1,
			0,
			"dBm",
		),
		newNumberRegisterStruct(
			"Ble",
			"ReceivedCount",
			"Received count",
			1001,
			0,
			false,
			false,
			false,
			1,
			0,
			"",
		),
	)
	rl.AppendTextRegisterStruct(
		newTextRegisterStruct(
			"Ble",
			"Address",
			"Address",
			1002,
			0,
			false,
			false,
		),
		newTextRegisterStruct(
			"Ble",
			"Name",
			"Name",
			1003,
			0,
			false,
			false,
		),
	)
}

// AppendBleTestRecord appends the registers of the test record (used by Victron's software test applications).
func AppendBleTestRecord(rl *RegisterList) {
	rl.AppendNumberRegisterStruct(
		newNumberRegisterStruct(
			"Product",
			"Uptime",
			"Device uptime",
			205,
			0,
			false,
			false,
			false,
			1,
			0,
			"s",
		),
		newNumberRegisterStruct(
			"Monitor",
			"Temperature",
			"Temperature",
			100,
			0,
			false,
			false,
			true,
			1,
			0,
			"°C",
		),
	)
}
