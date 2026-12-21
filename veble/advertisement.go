package veble

// Advertisement is one Victron manufacturer-data payload received for a single device.
type Advertisement struct {
	ManufacturerData []byte // WITHOUT the 2-byte company id; starts with 0x10 for Instant Readout
	RSSI             int    // dBm
	Address          string // MAC address as reported by the BLE stack, e.g. "e6:75:a3:1e:a8:72"
	Name             string // local name from the BLE stack

	// PrevDuplicateCount is the number of duplicates of the previous forwarded advertisement of the same device
	// that were dropped by the deduplication process. 0 if the source does not deduplicate.
	PrevDuplicateCount int
}
