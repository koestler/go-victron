// Package registerapi gives per-register access to Victron devices over VE.Direct (serial, polling)
// and VE.BLE (Instant Readout advertisements) behind the common Device interface.
//
// The package contains no driver: the serial port (vedirect.IOPort) and the source of advertisements (BleMux)
// are injected, and no goroutines are started. All callbacks run synchronously in the caller's goroutine.
package registerapi
