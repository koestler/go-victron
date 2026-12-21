// Package veblemux dispatches Victron BLE advertisements to per-device subscribers.
// It is independent of any Bluetooth stack: the consumer feeds raw advertisements into Mux.Handle.
package veblemux

import (
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/koestler/go-victron/veble"
	"github.com/koestler/go-victron/veconst"
	"github.com/koestler/go-victron/velog"
)

var ErrInvalidConfig = errors.New("invalid veblemux config")

const DefaultBufferSize = 16

type RawAdvertisement struct {
	Address          string // e.g. "e6:75:a3:1e:a8:72"
	Name             string // local name, may be empty (only present in some packets / scan responses)
	RSSI             int
	ManufacturerData []byte // raw, INCLUDING the 2-byte little-endian company id
}

type Config struct {
	BufferSize  int          // per Subscribe / Unmatched channel, must be > 0. Default: DefaultBufferSize
	DebugLogger velog.Logger // optional: nil (default) = no debug output
}

func DefaultConfig() Config {
	return Config{BufferSize: DefaultBufferSize}
}

// Mux is safe for concurrent use.
type Mux struct {
	cfg    Config
	logger velog.Logger

	mu        sync.Mutex
	closed    bool
	nextId    uint64
	subs      map[string]map[uint64]chan veble.Advertisement // key: normalized address
	unmatched map[uint64]chan RawAdvertisement
	names     map[string]string // last non-empty local name per normalized address
}

func New(cfg Config) (*Mux, error) {
	if cfg.BufferSize <= 0 {
		return nil, fmt.Errorf("%w: BufferSize must be > 0", ErrInvalidConfig)
	}
	var logger velog.Logger = velog.NoOpLogger{}
	if cfg.DebugLogger != nil {
		logger = cfg.DebugLogger
	}
	return &Mux{
		cfg:       cfg,
		logger:    logger,
		subs:      make(map[string]map[uint64]chan veble.Advertisement),
		unmatched: make(map[uint64]chan RawAdvertisement),
		names:     make(map[string]string),
	}, nil
}

// normalizeAddress makes addresses comparable regardless of case and separators.
func normalizeAddress(address string) string {
	return strings.ToLower(strings.NewReplacer(":", "", "-", "").Replace(address))
}

// Handle is called from the consumer's scan callback (may be called concurrently).
// It keeps only Victron manufacturer data, strips the company id, remembers the last non-empty local name per address
// (display only, never used for routing) and routes the advertisement to the subscribers of its address,
// or to Unmatched if there are none.
func (m *Mux) Handle(a RawAdvertisement) {
	if len(a.ManufacturerData) < 2 || binary.LittleEndian.Uint16(a.ManufacturerData) != veconst.BleManufacturerId {
		return
	}

	key := normalizeAddress(a.Address)

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return
	}

	if a.Name != "" {
		m.names[key] = a.Name
	} else {
		a.Name = m.names[key]
	}

	subs := m.subs[key]
	if len(subs) == 0 {
		for _, ch := range m.unmatched {
			select {
			case ch <- a:
			default:
				m.logger.Printf("veblemux: unmatched subscriber too slow, dropping advertisement of %s", a.Address)
			}
		}
		return
	}

	adv := veble.Advertisement{
		ManufacturerData: a.ManufacturerData[2:],
		RSSI:             a.RSSI,
		Address:          a.Address,
		Name:             a.Name,
	}
	for _, ch := range subs {
		select {
		case ch <- adv:
		default:
			m.logger.Printf("veblemux: subscriber too slow, dropping advertisement of %s", a.Address)
		}
	}
}

// Subscribe returns a channel receiving advertisements of the device with the given address.
// Addresses are compared case-insensitively, ignoring ':' and '-'. unsubscribe removes and closes the channel.
// On a closed Mux the returned channel is already closed.
func (m *Mux) Subscribe(address string) (ch <-chan veble.Advertisement, unsubscribe func()) {
	key := normalizeAddress(address)
	c := make(chan veble.Advertisement, m.cfg.BufferSize)

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		close(c)
		return c, func() {}
	}

	id := m.nextId
	m.nextId++
	if m.subs[key] == nil {
		m.subs[key] = make(map[uint64]chan veble.Advertisement)
	}
	m.subs[key][id] = c

	return c, func() {
		m.mu.Lock()
		defer m.mu.Unlock()
		if _, ok := m.subs[key][id]; !ok {
			return
		}
		delete(m.subs[key], id)
		if len(m.subs[key]) == 0 {
			delete(m.subs, key)
		}
		close(c)
	}
}

// Unmatched returns a channel receiving all Victron advertisements not matched by any subscriber
// (for discovery), including address and name.
func (m *Mux) Unmatched() (ch <-chan RawAdvertisement, unsubscribe func()) {
	c := make(chan RawAdvertisement, m.cfg.BufferSize)

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		close(c)
		return c, func() {}
	}

	id := m.nextId
	m.nextId++
	m.unmatched[id] = c

	return c, func() {
		m.mu.Lock()
		defer m.mu.Unlock()
		if _, ok := m.unmatched[id]; !ok {
			return
		}
		delete(m.unmatched, id)
		close(c)
	}
}

// Close closes all subscriber channels; later Handle calls are ignored.
func (m *Mux) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return
	}
	m.closed = true

	for key, subs := range m.subs {
		for _, ch := range subs {
			close(ch)
		}
		delete(m.subs, key)
	}
	for id, ch := range m.unmatched {
		close(ch)
		delete(m.unmatched, id)
	}
}
