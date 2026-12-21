package veble

import (
	"errors"
	"testing"

	"github.com/koestler/go-victron/velog"
)

func TestAdvertisementDecodeNotVictron(t *testing.T) {
	for _, data := range [][]byte{nil, {0xe1}, {0x4c, 0x00, 0x10}} {
		_, err := Advertisement{ManufacturerData: data}.Decode(velog.NoOpLogger{})
		if !errors.Is(err, ErrNotVictron) {
			t.Errorf("data=%x: expected ErrNotVictron, got %v", data, err)
		}
	}
}

func TestAdvertisementDecodeStripsCompanyId(t *testing.T) {
	_, err := Advertisement{ManufacturerData: []byte{0xe1, 0x02, 0x20, 0, 0, 0, 0, 0, 0, 0, 0}}.Decode(velog.NoOpLogger{})
	if !errors.Is(err, ErrInvalidPrefix) {
		t.Errorf("expected ErrInvalidPrefix from DecodeFrame, got %v", err)
	}
}
