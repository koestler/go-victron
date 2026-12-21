package veblemux

import (
	"errors"
	"testing"

	"github.com/koestler/go-victron/veble"
)

func raw(address, name string, payload ...byte) veble.Advertisement {
	return veble.Advertisement{
		Address:          address,
		Name:             name,
		RSSI:             -60,
		ManufacturerData: append([]byte{0xe1, 0x02}, payload...),
	}
}

func newMux(t *testing.T) *Mux {
	t.Helper()
	m, err := New(DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m.Close)
	return m
}

// handle feeds a into m and returns once it is processed: run handles requests sequentially, so the
// round trip of an unsubscribe request is completed after the preceding advertisement was routed.
func handle(t *testing.T, m *Mux, a veble.Advertisement) {
	t.Helper()
	m.Handle(a)
	_, unsubscribe := m.Subscribe("flush")
	unsubscribe()
}

func recv(t *testing.T, ch <-chan veble.DedupAdvertisement) (a veble.DedupAdvertisement, ok bool) {
	t.Helper()
	select {
	case a, ok = <-ch:
	default:
		t.Fatal("no advertisement available")
	}
	return
}

func TestNewInvalidConfig(t *testing.T) {
	if _, err := New(Config{}); !errors.Is(err, ErrInvalidConfig) {
		t.Errorf("expected ErrInvalidConfig, got %v", err)
	}
}

func TestSubscribe(t *testing.T) {
	t.Run("routes by normalized address", func(t *testing.T) {
		m := newMux(t)
		ch, unsub := m.Subscribe("E6-75-A3-1E-A8-72")
		defer unsub()
		other, unsubOther := m.Subscribe("e6:75:a3:1e:a8:73")
		defer unsubOther()

		handle(t, m, raw("e6:75:a3:1e:a8:72", "", 0x10, 0x01))

		a, _ := recv(t, ch)
		if string(a.ManufacturerData) != "\xe1\x02\x10\x01" || a.RSSI != -60 || a.Address != "e6:75:a3:1e:a8:72" {
			t.Errorf("unexpected advertisement: %+v", a)
		}
		if len(other) != 0 {
			t.Error("advertisement routed to the wrong subscriber")
		}
	})

	t.Run("multiple subscribers for the same address", func(t *testing.T) {
		m := newMux(t)
		c0, u0 := m.Subscribe("aa:bb")
		defer u0()
		c1, u1 := m.Subscribe("aa:bb")
		defer u1()
		handle(t, m, raw("aa:bb", "", 0x10))
		recv(t, c0)
		recv(t, c1)
	})

	t.Run("caches the last known name", func(t *testing.T) {
		m := newMux(t)
		ch, unsub := m.Subscribe("aa:bb")
		defer unsub()

		handle(t, m, raw("aa:bb", "", 0x10))
		if a, _ := recv(t, ch); a.Name != "" {
			t.Errorf("unexpected name %q", a.Name)
		}
		handle(t, m, raw("aa:bb", "SmartSolar", 0x10))
		handle(t, m, raw("aa:bb", "", 0x10))
		recv(t, ch)
		if a, _ := recv(t, ch); a.Name != "SmartSolar" {
			t.Errorf("expected cached name, got %q", a.Name)
		}
	})

	t.Run("drops advertisements for a slow subscriber", func(t *testing.T) {
		m, err := New(Config{BufferSize: 2})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(m.Close)
		ch, unsub := m.Subscribe("aa:bb")
		defer unsub()
		for i := 0; i < 5; i++ {
			handle(t, m, raw("aa:bb", "", 0x10))
		}
		if len(ch) != 2 {
			t.Errorf("expected 2 buffered advertisements, got %d", len(ch))
		}
	})

	t.Run("unsubscribe is idempotent and closes the channel", func(t *testing.T) {
		m := newMux(t)
		ch, unsub := m.Subscribe("aa:bb")
		unsub()
		unsub()
		if _, ok := <-ch; ok {
			t.Error("channel not closed")
		}
		handle(t, m, raw("aa:bb", "", 0x10))
	})
}

func TestIgnoresNonVictron(t *testing.T) {
	m := newMux(t)
	un, unsub := m.Unmatched()
	defer unsub()
	handle(t, m, veble.Advertisement{Address: "aa:bb", ManufacturerData: []byte{0x4c, 0x00, 0x10}})
	handle(t, m, veble.Advertisement{Address: "aa:bb", ManufacturerData: []byte{0xe1}})
	if len(un) != 0 {
		t.Error("non Victron data must be ignored")
	}
}

func TestUnmatched(t *testing.T) {
	m := newMux(t)
	un, unsubUn := m.Unmatched()
	defer unsubUn()

	handle(t, m, raw("aa:bb", "Dev", 0x10))
	if a := <-un; a.Address != "aa:bb" || a.Name != "Dev" || len(a.ManufacturerData) != 3 {
		t.Errorf("unexpected unmatched advertisement: %+v", a)
	}

	ch, unsub := m.Subscribe("aa:bb")
	handle(t, m, raw("aa:bb", "", 0x10))
	if len(un) != 0 {
		t.Error("matched advertisement delivered to Unmatched")
	}
	recv(t, ch)

	unsub()
	handle(t, m, raw("aa:bb", "", 0x10))
	if len(un) != 1 {
		t.Error("expected advertisement in Unmatched after unsubscribe")
	}
}

func TestClose(t *testing.T) {
	m := newMux(t)
	ch, unsub := m.Subscribe("aa:bb")
	un, unsubUn := m.Unmatched()
	m.Close()
	m.Close()
	if _, ok := <-ch; ok {
		t.Error("subscriber channel not closed")
	}
	if _, ok := <-un; ok {
		t.Error("unmatched channel not closed")
	}
	unsub()
	unsubUn()
	handle(t, m, raw("aa:bb", "", 0x10))

	late, _ := m.Subscribe("aa:bb")
	if _, ok := <-late; ok {
		t.Error("subscribe on closed mux must return a closed channel")
	}
}
