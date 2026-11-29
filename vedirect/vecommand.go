package vedirect

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"time"
)

// commandTimeout bounds the duration of a single command including waiting for its response.
const commandTimeout = 250 * time.Millisecond

// VeCommandGet fetches the addressed register and returns its raw value or an error.
// Each try is bounded by commandTimeout. Malformed replies and timeouts are retried; transport errors, device errors
// and a done ctx end the call immediately. The error of the last try is wrapped when giving up.
func (vd *Vedirect) VeCommandGet(ctx context.Context, address uint16) (value []byte, err error) {
	if vd.cfg.DebugLogger != nil {
		vd.debugPrintf("VeCommandGet(address=0x%X) begin", address)
		defer func() {
			vd.debugPrintf("VeCommandGet(address=0x%X) end value=%q, err=%v", address, value, err)
		}()
	}

	// fetch response using multiple tries to
	// deal with old data in the tx buffer of the VE.Direct device and our rx buffer
	const numTries = 8
	for try := 0; try < numTries; try++ {
		if err = context.Cause(ctx); err != nil {
			return
		}

		var rawValues []byte
		rawValues, err = vd.VeCommand(ctx, VeCommandGet, address)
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

		if len(rawValues) < 3 {
			err = fmt.Errorf("%w: response too short, len(rawValues)=%d", ErrProtocol, len(rawValues))
			continue
		}

		// check address
		responseAddress := uint16(littleEndianBytesToUint(rawValues[0:2]))
		if address != responseAddress {
			err = fmt.Errorf("%w: address != responseAddress, 0x%X != 0x%X", ErrProtocol, address, responseAddress)
			if try > 0 {
				vd.debugPrintf("retry try=%d err=%v", try, err)
			}
			continue
		}

		// check flag
		responseFlag := VeResponseFlag(littleEndianBytesToUint(rawValues[2:3]))
		if e := responseError(responseFlag); e != nil {
			// do not retry an error returned by the device for the correct address as it will not change
			err = e
			return
		}

		// extract value
		value = rawValues[3:]
		return
	}

	err = fmt.Errorf("gave up after %d tries, last err: %w", numTries, err)
	return
}

// VeCommand sends the given command and returns the raw response or an error.
// address is only used for VeCommandGet and VeCommandSet commands.
// The command is bounded by commandTimeout; ErrCommandTimeout is returned when it expires.
// When ctx is done before, its cause is returned.
func (vd *Vedirect) VeCommand(ctx context.Context, command VeCommand, address uint16) (values []byte, err error) {
	if vd.cfg.DebugLogger != nil {
		vd.debugPrintf("VeCommand(command=0x%X, address=0x%X) begin", command, address)
		defer func() {
			vd.debugPrintf("VeCommand end values=%q err=%v", values, err)
		}()
	}

	var param []byte
	if command == VeCommandGet || command == VeCommandSet {
		id := []byte{byte(address), byte(address >> 8)}
		param = append(id, 0x00)
	}

	var responseData []byte
	responseData, err = vd.sendReceive(ctx, command, param)
	if err != nil {
		return
	}

	if len(responseData) < 7 {
		err = fmt.Errorf("%w: responseData too short, len(responseData)=%d", ErrProtocol, len(responseData))
		return
	}

	// extract and check command
	var response VeResponse
	s := string(responseData[0])
	if i, e := strconv.ParseUint(s, 16, 8); e != nil {
		err = fmt.Errorf("%w: cannot parse response, address=0x%X, s=%q: %v", ErrProtocol, address, s, e)
		return
	} else {
		response = VeResponse(i)
	}

	expectedResponse := ResponseForCommand(command)
	if expectedResponse != response {
		err = fmt.Errorf("%w: expectedResponse != response, 0x%X != 0x%X", ErrProtocol, expectedResponse, response)
		return
	}

	// extract data
	hexData := responseData[1:]
	if len(hexData)%2 != 0 {
		err = fmt.Errorf("%w: received an odd number of hex bytes, len(hexData)=%d", ErrProtocol, len(hexData))
		return
	}

	numbBytes := len(hexData) / 2
	binData := make([]byte, numbBytes)

	if n, e := hex.Decode(binData, hexData); e != nil || n != numbBytes {
		err = fmt.Errorf("%w: hex to bin conversion failed: n=%d, e=%v", ErrProtocol, n, e)
		return
	}

	// extract and check checksum
	values = binData[:len(binData)-1]
	responseChecksum := binData[len(binData)-1]

	checksum := computeChecksum(byte(response), values)
	if checksum != responseChecksum {
		err = fmt.Errorf("%w: checksum != responseChecksum, 0x%X != 0x%X", ErrProtocol, checksum, responseChecksum)
		return
	}

	return
}

func (vd *Vedirect) sendReceive(ctx context.Context, cmd VeCommand, data []byte) (response []byte, err error) {
	defer func() { vd.ioLoggerLineEnd("sendReceive(0x%X, %q), err=%v", cmd, data, err) }()

	ctx, cancel := context.WithTimeoutCause(ctx, commandTimeout, ErrCommandTimeout)
	defer cancel()

	if vd.cfg.DebugLogger != nil {
		vd.debugPrintf("sendReceive(cmd=0x%X, data=%q) begin", cmd, data)
		defer func() {
			vd.debugPrintf("sendReceive end response=%q err=%v", response, err)
		}()
	}

	now := time.Now()
	if now.Sub(vd.lastSent) > 100*time.Millisecond {
		// after a while, the BMV starts sending asynchronous messages
		// flush the receiver to get rid of them before sending a command
		// otherwise we might use up all tries in VeCommandGet
		vd.flushReceiver()
	}
	vd.lastSent = now

	if err = context.Cause(ctx); err != nil {
		return
	}

	err = vd.sendCommand(cmd, data)
	if err != nil {
		return
	}

	response, err = vd.receiveResponse(ctx)
	return
}

func (vd *Vedirect) sendCommand(cmd VeCommand, data []byte) (err error) {
	if vd.cfg.DebugLogger != nil {
		vd.debugPrintf("sendCommand(cmd=0x%X, data=%q) begin", cmd, data)
		defer func() {
			vd.debugPrintf("sendCommand end err=%v", err)
		}()
	}

	checksum := computeChecksum(byte(cmd), data)
	str := fmt.Sprintf(":%X%X%02X\n", cmd, data, checksum)
	_, err = vd.write([]byte(str))
	return
}

func (vd *Vedirect) receiveResponse(ctx context.Context) (data []byte, err error) {
	if vd.cfg.DebugLogger != nil {
		vd.debugPrintf("receiveResponse() begin")
		defer func() {
			vd.debugPrintf("receiveResponse end data=%q, err=%v", data, err)
		}()
	}

	var received []byte
	for {
		if err = context.Cause(ctx); err != nil {
			return
		}

		// search start marker
		_, err = vd.recvUntil(':')
		if err != nil {
			return
		}

		// search end marker
		received, err = vd.recvUntil('\n')
		if err != nil {
			return
		}

		// a colon inside the candidate is the start of a newer frame;
		// the earlier bytes are text data or a truncated frame, discard them
		if i := bytes.LastIndexByte(received, ':'); i >= 0 {
			received = received[i+1:]
		}

		if len(received) > 0 && received[0] == 'A' {
			vd.debugPrintf("async message received; ignore and read next response")
		} else if !isHexFrame(received) {
			vd.debugPrintf("malformed frame received, ignore and read next response")
		} else {
			data = received
			return
		}
	}
}

func isHexFrame(b []byte) bool {
	if len(b) == 0 {
		return false
	}
	for _, c := range b {
		if !(c >= '0' && c <= '9' || c >= 'A' && c <= 'F' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}
