# Changelog

## 0.8.0
- registerapi: add `Unit()` to the `RegisterValue` interface
- registerapi: replace CommaString with SetNames
- veproduct: return `unknown` for unknown products
- veconst: add json marshaling for enum sets

## 0.7.2
- **BREAKING**: vedirect: replace `PingResponse.{Major,Minor,ReleaseCandidate,Version}` with `PingResponse.FirmwareVersion()`
- vedirect: Add FirmwareVersion()

## 0.7.1
- Replace UsbVendorId, UsbProductId with UsbCableVendorId,UsbCableModelId,UsbCableManufacturer,UsbCableProduct

## 0.7.0
- **BREAKING**: replace vedirectapi with new registerapi covering both vedirect and veble
- **BREAKING**: rework veble package, support json and string encode of records
- Expose various new consts: vedirect.{UsbVendorId,UsbProductId,SerialRate,DataBits,ReadTimeout}
- require Go 1.27
- veconst: enums implement `encoding.TextMarshaler`, so they are encoded by name in JSON.
- Implement veblemux: a driver-agnostic dispatcher for Victron BLE advertisements
- vedirect: rework retrying of Ping, GetDeviceId a bit
- vedirect: Ping now returns the firmware version, expose it as register

## 0.6.0
- **BREAKING**: `vedirect` commands (`VeCommand`, `VeCommandGet`, `Ping`, `GetDeviceId`, `Get{Uint,Int}[NA]`, `GetString`)
  and `vedirectapi` (`NewRegisterApi`, `Read*Register`) now take a `context.Context`.
- Timeout commands after 250ms, return `vedirect.ErrCommandTimeout`.
- **BREAKING**: Removed `vedirectapi.ErrCtxDone`; use `errors.Is(err, context.Canceled)` or `context.DeadlineExceeded`.
- vedirect: ping validates response, fail on unknown flag
- check int size, support 24 bit values well
- vedirect: resynchronize on a fresh colon
- veconst: factories return an an invalid enum / enum for raw values that over- or underflow
- veble: check encryption key length
- vedirect: change retry logic
- Require Go 1.24.

## 0.5.0
- **BREAKING**: The `vecli` debug tool moved to https://github.com/koestler/go-victron-cli. This repository is now a pure library.
- **BREAKING**: Removed `vedirectapi.NewSerialRegisterApi`; open the serial port yourself and use `NewRegisterApi`.
  This drops the `tarm/serial`, `cobra`, `go-bluetooth` and `go-cmp` dependencies, so the module no longer has any dependencies.
- **BREAKING**: Renamed package `log` to `velog`.
- **BREAKING**: `veconst` refactored to get rid of global maps: new `Factory`, `EnumFactory` and `EnumSetFactory` types,
  `Valid` on enum sets, and `IntToStringMap` in the factory interfaces. Callers of `veconst` enums must be adapted.
- veble: BLE decoding and parsing were reorganized and various bugs were fixed.
- veconst: missing inverter states added.
- vedirect: correctly handle NaN in numbers, change io logging logic.
- vedirectapi: wrap the context error in `ErrCtxDone`, make `FileLogger` and `LookupIOPort` goroutine-safe.
- veregister: align `InvProtUbatDynCutoffEnable` category with sibling registers.

## 0.4.0
- Veproduct: renamed SmartSolarMPPT70_10rev2 (0xA074), PhoenixInverter{12V,24V,48V}{1600,2000,3000}VA230V
- Veproduct: Add various new BlueSolarMPPT devices, add TypeOrionXS 
- Veregister: fix wrong signedness of BMV AuxVoltage, MainVoltageMinimum, MainVoltageMaximum
  and wrong unit casing of solar LoadSwitchHighLevel/LoadSwitchLowLevel.
- Require Go 1.22 (previously 1.21).
- Rename inconsistent names (DecodeSolarChargerRecord, LynxSmartBmsRecord, InverterWarningReason*, LiFePO4) and fix typos.
- vedirect/vedirectapi/veconst/ble bugs: Improve error handling, fix possible panics, make ordering deterministic, check for enum overflow
- vedirect: fix command checksum being sent with a single hex digit when below 0x10.
- veregister: fix duplicate sort value

## 0.3.0
- fix exposed names:
  - Corrected the exposed name to `SmartSolarMPPT150_45rev3`.
- fix various typos in comments

## 0.2.1
- veregister: filter unavailable ProductRevision and Description registers for BMV700,BMV702,BMV700H

## 0.2.0
- veregister: add solar load registers for 10/15/20A solar chargers.

## 0.1.0
- veproduct.Type: add IsBMV, IsSolar, and IsInverter methods.
- veproduct.Product: add MaxPanelVoltage and MaxPanelCurrent methods.
- veproduct: Replace TestGetRegisterListByProductType by TestGetRegisterListByProduct.
  This is done because some solar chargers do not have the Panel current available.
