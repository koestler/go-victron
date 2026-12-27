// Package vedirect implements the VE.Direct serial protocol.
//
// A Vedirect instance is not safe for concurrent use. Callers must serialize
// all calls on the same instance.
package vedirect

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/koestler/go-victron/velog"
)

// Serial port configuration is:
//   Baud rate: 19200
//   Data bits: 8
//   Parity: none
//   Stop bits: 1
//   Flow control: none

// UsbCableVendorId and UsbCableModelId are the generic FTDI USB IDs (0403 is FTDI's vendor ID, 6015 is
// the default product ID of the FT230X chip used in the VE.Direct to USB cable). They are not Victron
// specific, so other FTDI FT230X devices share them. Also compare UsbCableManufacturer and UsbCableProduct.
const (
	UsbCableVendorId uint16 = 0x0403
	UsbCableModelId  uint16 = 0x6015
)

// UsbCableManufacturer and UsbCableProduct are the USB string descriptors programmed into the
// cable's FTDI chip by Victron. They appear e.g. in /dev/serial/by-id/usb-VictronEnergy_BV_VE_Direct_cable_<serial>-if00-port0.
const (
	UsbCableManufacturer = "VictronEnergy BV"
	UsbCableProduct      = "VE Direct cable"
)

// BaudRate is the serial port baud rate for VE.Direct communication.
const BaudRate = 19200

// DataBits is the number of data bits for VE.Direct communication.
const DataBits = 8

// ReadTimeout is the recommended read timeout of the serial port. It must stay below the internal command
// timeout so that a silent device is detected by the port before a command times out.
const ReadTimeout = 200 * time.Millisecond

// IOPort is the interface for the underlying serial port.
// Every operation must return in finite time, even if the device is unresponsive
// or disconnected. The implementation is responsible for enforcing timeouts on
// operations that can block. vedirect bounds every command by an internal timeout and checks it, as well as
// the caller's context, between received frames; it cannot interrupt a port call that is already blocking.
type IOPort interface {
	io.ReadWriteCloser
	Flush() error
}

// Config is the configuration for a Vedirect instance. The empty configuration is valid and can be used as a default.
type Config struct {
	DebugLogger velog.Logger // optional: a logger for debug output; if nil, no debug output is written
	IoLogger    velog.Logger // optional: a logger for all io operations; if nil, no io output is written
}

// DefaultConfig returns the empty configuration: no debug and no io output.
func DefaultConfig() Config {
	return Config{}
}

// Vedirect is the main struct for the VE.Direct serial protocol driver.
// There should be one instance per physical device.
type Vedirect struct {
	ioPort   IOPort
	cfg      Config
	reader   *bufio.Reader
	lastSent time.Time

	logDebugIndent int
	logIoTxBuff    []byte
	logIoRxBuff    []byte
}

// NewVedirect creates a new Vedirect instance.
func NewVedirect(ioPort IOPort, cfg Config) (*Vedirect, error) {
	vd := &Vedirect{
		ioPort:         ioPort,
		cfg:            cfg,
		reader:         bufio.NewReader(ioPort),
		logDebugIndent: 0,
	}
	if vd.cfg.IoLogger != nil {
		vd.resetIoLogBuffers()
	}
	return vd, nil
}

func (vd *Vedirect) resetIoLogBuffers() {
	vd.logIoTxBuff = make([]byte, 0, 32)
	vd.logIoRxBuff = make([]byte, 0, 32)
}

// Ping sends a ping command to the device and waits for a response.
// It returns the decoded firmware version and type.
func (vd *Vedirect) Ping(ctx context.Context) (resp PingResponse, err error) {
	if vd.cfg.DebugLogger != nil {
		vd.debugPrintf("Ping() begin")
		defer func() {
			vd.debugPrintf("Ping end resp=%v err=%v", resp, err)
		}()
	}

	values, err := vd.VeCommand(ctx, VeCommandPing, 0)
	if err != nil {
		return
	}

	// the response consists of the 16 bit firmware version
	if len(values) != 2 {
		err = fmt.Errorf("%w: unexpected ping response length, len(values)=%d", ErrProtocol, len(values))
		return
	}
	resp = PingResponse(binary.LittleEndian.Uint16(values))
	return
}

// FirmwareVersion fetches the firmware version of the device. It is taken from the ping response if it contains
// one, otherwise it is read from the firmware version register.
func (vd *Vedirect) FirmwareVersion(ctx context.Context) (version FirmwareVersion, err error) {
	if vd.cfg.DebugLogger != nil {
		vd.debugPrintf("FirmwareVersion() begin")
		defer func() {
			vd.debugPrintf("FirmwareVersion end version=%v err=%v", version, err)
		}()
	}

	ping, err := vd.Ping(ctx)
	if err != nil {
		return
	}

	if version = ping.FirmwareVersion(); version.Available() {
		return
	}

	raw, err := vd.GetUint(ctx, registerFirmwareVersion)
	if err != nil {
		return
	}

	version = FirmwareVersion24b{raw: raw}
	return
}

// GetDeviceId fetches what Victron Energy calls the device id.
// It is not a serial number, but it is a product id which can be decoded using veproduct.
func (vd *Vedirect) GetDeviceId(ctx context.Context) (deviceId uint16, err error) {
	if vd.cfg.DebugLogger != nil {
		vd.debugPrintf("GetDeviceId() begin")
		defer func() {
			vd.debugPrintf("GetDeviceId end deviceId=%x err=%v", deviceId, err)
		}()
	}

	for try := range numTries {
		if err = context.Cause(ctx); err != nil {
			return
		}

		var rawValue []byte
		rawValue, err = vd.VeCommand(ctx, VeCommandDeviceId, 0)
		if err == nil && len(rawValue) < 2 {
			err = fmt.Errorf("%w: device id response too short, len(rawValue)=%d", ErrProtocol, len(rawValue))
		}
		if err != nil {
			// only protocol noise and lost replies are worth a retry; transport errors and a done ctx are terminal
			if !errors.Is(err, ErrProtocol) && !errors.Is(err, ErrCommandTimeout) {
				return
			}
			if try > 0 {
				vd.debugPrintf("retry try=%d err=%v", try, err)
			}
			continue
		}

		deviceId = binary.LittleEndian.Uint16(rawValue)
		return
	}

	err = fmt.Errorf("gave up after %d tries, last err: %w", numTries, err)
	return
}

// GetUint fetches the addressed register assuming it contains an unsigned integer of 1, 2, 3, 4 or 8 bytes.
func (vd *Vedirect) GetUint(ctx context.Context, address uint16) (value uint64, err error) {
	value, _, err = vd.GetUintNA(ctx, address)
	return
}

// GetUintNA fetches the addressed register assuming it contains an unsigned integer of 1, 2, 3, 4 or 8 bytes.
// Returns na=true if the register contains the "not available" value (all bits set, e.g. 0xFFFF for 16 bits).
func (vd *Vedirect) GetUintNA(ctx context.Context, address uint16) (value uint64, na bool, err error) {
	if vd.cfg.DebugLogger != nil {
		vd.debugPrintf("GetUintNA(address=0x%X) begin", address)
		defer func() {
			vd.debugPrintf("GetUintNA end value=%d na=%v err=%v", value, na, err)
		}()
	}

	rawValue, err := vd.VeCommandGet(ctx, address)
	if err != nil {
		return
	}

	if err = validateUintLength(rawValue); err != nil {
		return
	}

	value = littleEndianBytesToUint(rawValue)
	na = isNAUint(rawValue)
	return
}

// GetInt fetches the addressed register assuming it contains a signed integer of 1, 2, 3, 4 or 8 bytes.
func (vd *Vedirect) GetInt(ctx context.Context, address uint16) (value int64, err error) {
	value, _, err = vd.GetIntNA(ctx, address)
	return
}

// GetIntNA fetches the addressed register assuming it contains a signed integer of 1, 2, 3, 4 or 8 bytes.
// Returns na=true if the register contains the "not available" value (the maximum positive value, e.g. 0x7FFF for 16 bits).
func (vd *Vedirect) GetIntNA(ctx context.Context, address uint16) (value int64, na bool, err error) {
	if vd.cfg.DebugLogger != nil {
		vd.debugPrintf("GetIntNA(address=0x%X) begin", address)
		defer func() {
			vd.debugPrintf("GetIntNA end value=%d na=%v err=%v", value, na, err)
		}()
	}

	rawValue, err := vd.VeCommandGet(ctx, address)
	if err != nil {
		return
	}

	value, err = littleEndianBytesToInt(rawValue)
	if err != nil {
		return
	}
	na = isNAInt(rawValue)
	return
}

// GetString fetches the addressed register assuming it contains a string of arbitrary length.
func (vd *Vedirect) GetString(ctx context.Context, address uint16) (value string, err error) {
	if vd.cfg.DebugLogger != nil {
		vd.debugPrintf("GetString(address=0x%X) begin", address)
		defer func() {
			vd.debugPrintf("GetString end value=%v err=%v", value, err)
		}()
	}

	rawValue, err := vd.VeCommandGet(ctx, address)
	if err != nil {
		return
	}

	value = string(bytes.TrimRightFunc(rawValue, func(r rune) bool { return r == 0 }))
	return
}
