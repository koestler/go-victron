package veble

import (
	"encoding/binary"
	"errors"

	"github.com/koestler/go-victron/veconst"
	"github.com/koestler/go-victron/velog"
)

var ErrNotVictron = errors.New("manufacturer data is not from Victron")

// Advertisement is one manufacturer-data payload received for a single device.
type Advertisement struct {
	Address          string // MAC address as reported by the BLE stack, e.g. "e6:75:a3:1e:a8:72"
	Name             string // local name from the BLE stack; may be empty (veblemux fills in the last known name)
	RSSI             int    // dBm
	ManufacturerData []byte // raw, INCLUDING the 2-byte little-endian company id
}

// Decode decodes the manufacturer data into an EncryptedFrame, see DecodeFrame.
// It returns ErrNotVictron if the company id is not veconst.BleManufacturerId.
func (a Advertisement) Decode(l velog.Logger) (EncryptedFrame, error) {
	if len(a.ManufacturerData) < 2 || binary.LittleEndian.Uint16(a.ManufacturerData) != veconst.BleManufacturerId {
		return EncryptedFrame{}, ErrNotVictron
	}
	return DecodeFrame(a.ManufacturerData[2:], l)
}

// DedupAdvertisement is an Advertisement forwarded by a deduplicating source.
type DedupAdvertisement struct {
	Advertisement

	// PrevReceivedCount is the number of times the previous forwarded advertisement of the same device was received
	// (1 + the duplicates dropped by the deduplication). 0 if there is no previous one or if the source does not
	// deduplicate.
	PrevReceivedCount int
}
