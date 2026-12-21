package registerapi

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"errors"
	"math"
	"testing"
	"testing/synctest"

	"github.com/koestler/go-victron/veble"
	"github.com/koestler/go-victron/veconst"
	"github.com/koestler/go-victron/veproduct"
)

const testBleAddress = "e6:75:a3:1e:a8:72"

var testBleKey = []byte{0x01, 0x23, 0x45, 0x67, 0x89, 0xab, 0xcd, 0xef, 0x01, 0x23, 0x45, 0x67, 0x89, 0xab, 0xcd, 0xef}

// testRecordAdvertisement builds an advertisement carrying a TestRecord (uptime in s, temperature raw = °C + 40).
func testRecordAdvertisement(t *testing.T, product veproduct.Product, uptime, temperatureRaw uint64) veble.DedupAdvertisement {
	t.Helper()

	plain := make([]byte, 8)
	binary.LittleEndian.PutUint64(plain, uptime|temperatureRaw<<30)
	plain = plain[:5]

	const iv = 7
	block, err := aes.NewCipher(testBleKey)
	if err != nil {
		t.Fatal(err)
	}
	ivBytes := make([]byte, 16)
	binary.LittleEndian.PutUint16(ivBytes, iv)
	encrypted := make([]byte, len(plain))
	cipher.NewCTR(block, ivBytes).XORKeyStream(encrypted, plain)

	data := []byte{0xe1, 0x02, 0x10, 0x02}
	data = binary.LittleEndian.AppendUint16(data, uint16(product))
	data = append(data, byte(veconst.BleTestRecord))
	data = binary.LittleEndian.AppendUint16(data, iv)
	data = append(data, testBleKey[0])
	data = append(data, encrypted...)

	return veble.DedupAdvertisement{
		Advertisement: veble.Advertisement{
			Address:          testBleAddress,
			Name:             "SmartSolar",
			RSSI:             -70,
			ManufacturerData: data,
		},
		PrevReceivedCount: 3,
	}
}

// fakeMux hands out a channel prefilled with the given advertisements.
type fakeMux struct {
	ch           chan veble.DedupAdvertisement
	subscribed   []string
	unsubscribed int
}

func newFakeMux(advs ...veble.DedupAdvertisement) *fakeMux {
	m := &fakeMux{ch: make(chan veble.DedupAdvertisement, len(advs)+1)}
	for _, a := range advs {
		m.ch <- a
	}
	return m
}

func (m *fakeMux) Subscribe(address string) (<-chan veble.DedupAdvertisement, func()) {
	m.subscribed = append(m.subscribed, address)
	return m.ch, func() { m.unsubscribed++ }
}

func newTestBle(t *testing.T, mux BleMux, opts ...func(*BleConfig)) (*BleDevice, *int) {
	t.Helper()
	cfg := DefaultBleConfig()
	cfg.Address = testBleAddress
	cfg.EncryptionKey = testBleKey
	connects := new(int)
	cfg.OnConnect = func(veproduct.Product) { *connects++ }
	for _, opt := range opts {
		opt(&cfg)
	}
	d, err := NewBle(cfg, mux)
	if err != nil {
		t.Fatal(err)
	}
	return d, connects
}

func TestBleDevice(t *testing.T) {
	const product = veproduct.Product(0xA056)

	t.Run("FetchAll", func(t *testing.T) {
		mux := newFakeMux(testRecordAdvertisement(t, product, 3600, 60))
		d, connects := newTestBle(t, mux)

		rv, err := d.FetchAll(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if got := rv.NumberValues["Uptime"].Value(); got != 3600 {
			t.Errorf("Uptime: got %v", got)
		}
		if got := rv.NumberValues["Temperature"].Value(); got != 20 {
			t.Errorf("Temperature: got %v", got)
		}
		if got := rv.NumberValues["Rssi"].Value(); got != -70 {
			t.Errorf("Rssi: got %v", got)
		}
		if got := rv.NumberValues["ReceivedCount"].Value(); got != 3 {
			t.Errorf("ReceivedCount: got %v", got)
		}
		if got := rv.TextValues["Address"].Value(); got != testBleAddress {
			t.Errorf("Address: got %v", got)
		}
		if got := rv.TextValues["Name"].Value(); got != "SmartSolar" {
			t.Errorf("Name: got %v", got)
		}
		if *connects != 1 {
			t.Errorf("expected OnConnect once, got %d", *connects)
		}
		if len(mux.subscribed) != 1 || mux.subscribed[0] != testBleAddress || mux.unsubscribed != 1 {
			t.Errorf("expected one subscription that was removed, got %v, unsubscribed=%d", mux.subscribed, mux.unsubscribed)
		}
	})

	t.Run("not available fields are NaN", func(t *testing.T) {
		mux := newFakeMux(testRecordAdvertisement(t, product, 1, 0x7F))
		d, _ := newTestBle(t, mux)

		rv, err := d.FetchAll(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if got := rv.NumberValues["Temperature"].Value(); !math.IsNaN(got) {
			t.Errorf("expected NaN, got %v", got)
		}
	})

	t.Run("Ping does not need the key", func(t *testing.T) {
		mux := newFakeMux(testRecordAdvertisement(t, product, 1, 60))
		d, connects := newTestBle(t, mux, func(cfg *BleConfig) {
			cfg.EncryptionKey = make([]byte, 16)
		})

		if p, err := d.Ping(t.Context()); err != nil || p != product {
			t.Errorf("Ping: %v, %v", p, err)
		}
		if *connects != 1 {
			t.Errorf("expected OnConnect once, got %d", *connects)
		}
	})

	t.Run("Stream skips unusable advertisements", func(t *testing.T) {
		notVictron := testRecordAdvertisement(t, product, 1, 60)
		notVictron.ManufacturerData = []byte{0x4c, 0x00, 0x01, 0x02}

		var errs []error
		mux := newFakeMux(
			notVictron,
			testRecordAdvertisement(t, product, 1, 60),
			testRecordAdvertisement(t, product, 2, 60),
		)
		d, connects := newTestBle(t, mux, func(cfg *BleConfig) {
			cfg.OnRecoverableError = func(err error) { errs = append(errs, err) }
		})

		var uptimes []float64
		h := DefaultValueHandler()
		h.Number = func(v NumberRegisterValue) {
			if v.Name() == "Uptime" {
				uptimes = append(uptimes, v.Value())
			}
		}
		close(mux.ch)

		if err := d.Stream(t.Context(), h); !errors.Is(err, ErrSourceClosed) {
			t.Errorf("expected ErrSourceClosed, got %v", err)
		}
		if len(uptimes) != 2 || uptimes[0] != 1 || uptimes[1] != 2 {
			t.Errorf("unexpected uptimes %v", uptimes)
		}
		if len(errs) != 0 {
			t.Errorf("a non-Victron advertisement must be ignored silently, got %v", errs)
		}
		if *connects != 1 {
			t.Errorf("expected OnConnect once, got %d", *connects)
		}
	})

	t.Run("wrong key is recoverable", func(t *testing.T) {
		var errs []error
		mux := newFakeMux(testRecordAdvertisement(t, product, 1, 60))
		close(mux.ch)
		d, connects := newTestBle(t, mux, func(cfg *BleConfig) {
			cfg.EncryptionKey = make([]byte, 16)
			cfg.OnRecoverableError = func(err error) { errs = append(errs, err) }
		})

		if err := d.Stream(t.Context(), DefaultValueHandler()); !errors.Is(err, ErrSourceClosed) {
			t.Errorf("expected ErrSourceClosed, got %v", err)
		}
		if len(errs) != 1 || !errors.Is(errs[0], veble.ErrEncryptionKeyMismatch) {
			t.Errorf("expected one ErrEncryptionKeyMismatch, got %v", errs)
		}
		if *connects != 0 {
			t.Errorf("a frame that cannot be decrypted must not connect, got %d", *connects)
		}
	})

	t.Run("product change", func(t *testing.T) {
		mux := newFakeMux(
			testRecordAdvertisement(t, product, 1, 60),
			testRecordAdvertisement(t, product+1, 2, 60),
		)
		d, _ := newTestBle(t, mux)

		if err := d.Stream(t.Context(), DefaultValueHandler()); !errors.Is(err, ErrProductChanged) {
			t.Errorf("expected ErrProductChanged, got %v", err)
		}
	})

	t.Run("silence", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			d, _ := newTestBle(t, newFakeMux())

			_, err := d.FetchAll(t.Context())
			if !errors.Is(err, ErrDeviceLost) || !errors.Is(err, ErrAdvertisementTimeout) {
				t.Errorf("expected ErrDeviceLost wrapping ErrAdvertisementTimeout, got %v", err)
			}
		})
	})

	t.Run("invalid config", func(t *testing.T) {
		cfg := DefaultBleConfig()
		cfg.Address = testBleAddress
		cfg.EncryptionKey = []byte("too short")
		if _, err := NewBle(cfg, nil); !errors.Is(err, ErrInvalidConfig) {
			t.Errorf("expected ErrInvalidConfig, got %v", err)
		}
	})
}
