package registerapi

import (
	"fmt"

	"github.com/koestler/go-victron/veblerecord"
	"github.com/koestler/go-victron/veconst"
)

// bleFields holds the fields of a decoded veblerecord record keyed by the name of the register they map to
// (see veregister.GetBleRegisterListByRecordType). Numbers are in the unit of the record field; the conversion
// to the register unit is done with the Factor() and Offset() of the register.
type bleFields struct {
	numbers    map[string]float64
	enums      map[string]veconst.Enum
	fieldLists map[string]veconst.EnumSet
}

func mapBleRecord(rec any) (bleFields, error) {
	var f bleFields

	switch r := rec.(type) {
	case veblerecord.TestRecord:
		f.numbers = map[string]float64{
			"Uptime":      r.Uptime,
			"Temperature": r.Temperature,
		}
	case veblerecord.SolarCharger:
		f.numbers = map[string]float64{
			"PanelPower":     r.PvPower,
			"ChargerCurrent": r.BatteryCurrent,
			"ChargerVoltage": r.BatteryVoltage,
			"YieldToday":     r.YieldToday,
			"LoadCurrent":    r.LoadCurrent,
		}
		f.enums = map[string]veconst.Enum{
			"State":            r.DeviceState,
			"ChargerErrorCode": r.ChargerError,
		}
	case veblerecord.BatteryMonitorRecord:
		f.numbers = map[string]float64{
			"CurrentHighRes":     r.BatteryCurrent,
			"MainVoltage":        r.BatteryVoltage,
			"SOC":                r.StateOfCharge,
			"BatteryTemperature": r.Temperature,
			"AuxVoltage":         r.AuxVoltage,
			"Consumed":           r.ConsumedAh,
			"TTG":                r.TTG,
			"MidPointVoltage":    r.MidVoltage,
			"AlarmReason":        float64(r.AlarmReason),
		}
		f.enums = map[string]veconst.Enum{"AuxMode": r.AuxMode}
	case veblerecord.InverterRecord:
		f.numbers = map[string]float64{
			"AcOutApparentPower": r.AcApparentPower,
			"AcOutVoltage":       r.AcVoltage,
			"AcOutCurrent":       r.AcCurrent,
			"DcChannel1Voltage":  r.BatteryVoltage,
		}
		f.enums = map[string]veconst.Enum{"DeviceState": r.DeviceState}
		f.fieldLists = map[string]veconst.EnumSet{"AlarmReason": r.AlarmReason}
	case veblerecord.DcDcConverterRecord:
		f.numbers = map[string]float64{
			"InputVoltage":  r.InputVoltage,
			"OutputVoltage": r.OutputVoltage,
			"OffReason":     float64(r.OffReason),
		}
		f.enums = map[string]veconst.Enum{
			"DeviceState":      r.DeviceState,
			"ChargerErrorCode": r.ChargerError,
		}
	case veblerecord.SmartLithiumRecord:
		f.numbers = map[string]float64{
			"MainVoltage":        r.BatteryVoltage,
			"BatteryTemperature": r.BatteryTemperature,
			"Cell1Voltage":       r.Cell1,
			"Cell2Voltage":       r.Cell2,
			"Cell3Voltage":       r.Cell3,
			"Cell4Voltage":       r.Cell4,
			"Cell5Voltage":       r.Cell5,
			"Cell6Voltage":       r.Cell6,
			"Cell7Voltage":       r.Cell7,
			"Cell8Voltage":       r.Cell8,
			"BmvFlags":           float64(r.BmvFlags),
			"SmartLithiumError":  float64(r.SmartLithiumError),
			"BalancerStatus":     float64(r.BalancerStatus),
		}
	case veblerecord.InverterRsRecord:
		f.numbers = map[string]float64{
			"CurrentHighRes": r.BatteryCurrent,
			"MainVoltage":    r.BatteryVoltage,
			"YieldToday":     r.YieldToday,
			"PanelPower":     r.PvPower,
			"AcOutPower":     r.AcOutPower,
		}
		f.enums = map[string]veconst.Enum{
			"DeviceState":      r.DeviceState,
			"ChargerErrorCode": r.ChargerError,
		}
	case veblerecord.GxDeviceRecord:
		f.numbers = map[string]float64{
			"Power":       r.BatteryPower,
			"MainVoltage": r.BatteryVoltage,
			"SOC":         r.SOC,
			"PanelPower":  r.PvPower,
			"DcPower":     r.DcPower,
		}
	case veblerecord.AcChargerRecord:
		f.numbers = map[string]float64{
			"BatteryVoltage1":    r.BatteryVoltage1,
			"BatteryCurrent1":    r.BatteryCurrent1,
			"BatteryVoltage2":    r.BatteryVoltage2,
			"BatteryCurrent2":    r.BatteryCurrent2,
			"BatteryVoltage3":    r.BatteryVoltage3,
			"BatteryCurrent3":    r.BatteryCurrent3,
			"BatteryTemperature": r.Temperature,
			"AcCurrent":          r.AcCurrent,
		}
		f.enums = map[string]veconst.Enum{
			"State":            r.DeviceState,
			"ChargerErrorCode": r.ChargerError,
		}
	case veblerecord.SmartBatteryProtectRecord:
		f.numbers = map[string]float64{
			"InputVoltage":  r.InputVoltage,
			"OutputVoltage": r.OutputVoltage,
			"DeviceState":   float64(r.DeviceState),
			"OutputState":   float64(r.OutputState),
			"ErrorCode":     float64(r.ErrorCode),
			"AlarmReason":   float64(r.AlarmReason),
			"WarningReason": float64(r.WarningReason),
			"OffReason":     float64(r.OffReason),
		}
	case veblerecord.LynxSmartBms:
		f.numbers = map[string]float64{
			"CurrentHighRes":     r.BatteryCurrent,
			"MainVoltage":        r.BatteryVoltage,
			"SOC":                r.SOC,
			"BatteryTemperature": r.Temperature,
			"Consumed":           r.ConsumedAh,
			"TTG":                r.TTG,
			"Error":              float64(r.Error),
			"IoStatus":           float64(r.IoStatus),
			"WarningsAlarms":     float64(r.WarningsAlarms),
		}
	case veblerecord.MultiRsRecord:
		f.numbers = map[string]float64{
			"CurrentHighRes":  r.BatteryCurrent,
			"MainVoltage":     r.BatteryVoltage,
			"YieldToday":      r.YieldToday,
			"PanelPower":      r.PvPower,
			"AcOutPower":      r.AcOutPower,
			"ActiveAcInPower": r.ActiveAcInPower,
		}
		f.enums = map[string]veconst.Enum{
			"DeviceState":      r.DeviceState,
			"ChargerErrorCode": r.ChargerError,
			"ActiveAcIn":       r.ActiveAcIn,
		}
	case veblerecord.VeBusRecord:
		f.numbers = map[string]float64{
			"CurrentHighRes":     r.BatteryCurrent,
			"MainVoltage":        r.BatteryVoltage,
			"SOC":                r.SOC,
			"BatteryTemperature": r.Temperature,
			"AcOutPower":         r.AcOutPower,
			"ActiveAcInPower":    r.ActiveAcInPower,
			"VeBusError":         float64(r.VeBusError),
		}
		f.enums = map[string]veconst.Enum{
			"DeviceState": r.DeviceState,
			"ActiveAcIn":  r.ActiveAcIn,
			"Alarm":       r.Alarm,
		}
	case veblerecord.DcEnergyMeterRecord:
		f.numbers = map[string]float64{
			"CurrentHighRes":     r.BatteryCurrent,
			"MainVoltage":        r.BatteryVoltage,
			"BatteryTemperature": r.Temperature,
			"AuxVoltage":         r.AuxVoltage,
			"BmvMonitorMode":     float64(r.BmvMonitorMode),
			"AlarmReason":        float64(r.AlarmReason),
		}
		f.enums = map[string]veconst.Enum{"AuxMode": r.AuxMode}
	default:
		return f, fmt.Errorf("%w: %T", veblerecord.ErrUnsupportedRecordType, rec)
	}

	return f, nil
}
