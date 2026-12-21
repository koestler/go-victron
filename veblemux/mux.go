// Package veblemux dispatches Victron BLE advertisements to per-device subscribers.
// It is independent of any Bluetooth stack: the consumer feeds raw advertisements into Mux.Handle.
package veblemux

import (
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/koestler/go-victron/veble"
	"github.com/koestler/go-victron/veconst"
	"github.com/koestler/go-victron/velog"
)

var ErrInvalidConfig = errors.New("invalid veblemux config")

const DefaultBufferSize = 16

type Config struct {
	BufferSize  int          // per Subscribe / Unmatched channel, must be > 0. Default: DefaultBufferSize
	DebugLogger velog.Logger // optional: nil (default) = no debug output
}

func DefaultConfig() Config {
	return Config{BufferSize: DefaultBufferSize}
}

// Mux is safe for concurrent use. All state is owned by the run goroutine started in New; the methods only
// communicate with it via channels, so no locking is needed. Call Close to stop the goroutine.
type Mux struct {
	cfg    Config
	logger velog.Logger

	handleChannel      chan veble.Advertisement
	subscribeChannel   chan subscribeRequest
	unsubscribeChannel chan unsubscribeRequest
	closeChannel       chan struct{}
	done               chan struct{} // closed when run has terminated
}

// state is only accessed by run.
type state struct {
	subscriptions map[string][]chan veble.DedupAdvertisement // key: normalized address
	unmatched     []chan veble.DedupAdvertisement
	names         map[string]string // last non-empty local name per normalized address
}

// subscribeRequest has exactly one of ch / unmatchedCh set.
type subscribeRequest struct {
	address     string // normalized
	ch          chan veble.DedupAdvertisement
	unmatchedCh chan veble.DedupAdvertisement
}

type unsubscribeRequest struct {
	address     string // normalized
	ch          chan veble.DedupAdvertisement
	unmatchedCh chan veble.DedupAdvertisement
	processed   chan struct{} // closed by run once the channel is removed and closed
}

func New(cfg Config) (*Mux, error) {
	if cfg.BufferSize <= 0 {
		return nil, fmt.Errorf("%w: BufferSize must be > 0", ErrInvalidConfig)
	}
	var logger velog.Logger = velog.NoOpLogger{}
	if cfg.DebugLogger != nil {
		logger = cfg.DebugLogger
	}
	m := &Mux{
		cfg:    cfg,
		logger: logger,

		handleChannel:      make(chan veble.Advertisement),
		subscribeChannel:   make(chan subscribeRequest),
		unsubscribeChannel: make(chan unsubscribeRequest),
		closeChannel:       make(chan struct{}),
		done:               make(chan struct{}),
	}
	go m.run()
	return m, nil
}

func (m *Mux) run() {
	defer close(m.done)

	st := state{
		subscriptions: make(map[string][]chan veble.DedupAdvertisement),
		names:         make(map[string]string),
	}

	for {
		select {
		case a := <-m.handleChannel:
			m.route(&st, a)
		case req := <-m.subscribeChannel:
			if req.unmatchedCh != nil {
				st.unmatched = append(st.unmatched, req.unmatchedCh)
				continue
			}
			st.subscriptions[req.address] = append(st.subscriptions[req.address], req.ch)
		case req := <-m.unsubscribeChannel:
			removeSubscription(&st, req)
			close(req.processed)
		case <-m.closeChannel:
			for _, subs := range st.subscriptions {
				for _, ch := range subs {
					close(ch)
				}
			}
			for _, ch := range st.unmatched {
				close(ch)
			}
			return
		}
	}
}

func removeSubscription(st *state, req unsubscribeRequest) {
	if req.unmatchedCh != nil {
		if i := slices.Index(st.unmatched, req.unmatchedCh); i >= 0 {
			st.unmatched = slices.Delete(st.unmatched, i, i+1)
			close(req.unmatchedCh)
		}
		return
	}

	subs := st.subscriptions[req.address]
	i := slices.Index(subs, req.ch)
	if i < 0 {
		return
	}
	// The (empty) slice is kept in the map on purpose: subscriptions are added and removed frequently and the number
	// of different addresses is small, so this avoids allocations and garbage.
	st.subscriptions[req.address] = slices.Delete(subs, i, i+1)
	close(req.ch)
}

func (m *Mux) route(st *state, a veble.Advertisement) {
	if len(a.ManufacturerData) < 2 || binary.LittleEndian.Uint16(a.ManufacturerData) != veconst.BleManufacturerId {
		return
	}

	key := normalizeAddress(a.Address)

	if a.Name != "" {
		st.names[key] = a.Name
	} else {
		a.Name = st.names[key]
	}

	adv := veble.DedupAdvertisement{Advertisement: a}

	subs := st.subscriptions[key]
	if len(subs) == 0 {
		for _, ch := range st.unmatched {
			select {
			case ch <- adv:
			default:
				m.logger.Printf("veblemux: unmatched subscriber too slow, dropping advertisement of %s", a.Address)
			}
		}
		return
	}

	for _, ch := range subs {
		select {
		case ch <- adv:
		default:
			m.logger.Printf("veblemux: subscriber too slow, dropping advertisement of %s", a.Address)
		}
	}
}

// normalizeAddress makes addresses comparable regardless of case and separators.
func normalizeAddress(address string) string {
	return strings.ToLower(strings.NewReplacer(":", "", "-", "").Replace(address))
}

// Handle is called from the consumer's scan callback (may be called concurrently).
// It keeps only Victron manufacturer data (the company id stays in ManufacturerData), remembers the last non-empty local name per address
// (display only, never used for routing) and routes the advertisement to the subscribers of its address,
// or to Unmatched if there are none. It is ignored after Close.
func (m *Mux) Handle(a veble.Advertisement) {
	select {
	case m.handleChannel <- a:
	case <-m.done:
	}
}

// Subscribe returns a channel receiving advertisements of the device with the given address.
// Addresses are compared case-insensitively, ignoring ':' and '-'. unsubscribe removes and closes the channel;
// it is idempotent. On a closed Mux the returned channel is already closed.
func (m *Mux) Subscribe(address string) (ch <-chan veble.DedupAdvertisement, unsubscribe func()) {
	key := normalizeAddress(address)
	c := make(chan veble.DedupAdvertisement, m.cfg.BufferSize)

	select {
	case m.subscribeChannel <- subscribeRequest{address: key, ch: c}:
	case <-m.done:
		close(c)
		return c, func() {}
	}

	return c, func() {
		m.unsubscribe(unsubscribeRequest{address: key, ch: c})
	}
}

// Unmatched returns a channel receiving all Victron advertisements not matched by any subscriber
// (for discovery), including address and name. On a closed Mux the returned channel is already closed.
func (m *Mux) Unmatched() (ch <-chan veble.DedupAdvertisement, unsubscribe func()) {
	c := make(chan veble.DedupAdvertisement, m.cfg.BufferSize)

	select {
	case m.subscribeChannel <- subscribeRequest{unmatchedCh: c}:
	case <-m.done:
		close(c)
		return c, func() {}
	}

	return c, func() {
		m.unsubscribe(unsubscribeRequest{unmatchedCh: c})
	}
}

// unsubscribe returns once the channel is closed. If run has terminated, it already closed all channels.
func (m *Mux) unsubscribe(req unsubscribeRequest) {
	req.processed = make(chan struct{})
	select {
	case m.unsubscribeChannel <- req:
		<-req.processed
	case <-m.done:
	}
}

// Close closes all subscriber channels and stops the mux; later Handle calls are ignored. It is idempotent.
func (m *Mux) Close() {
	select {
	case m.closeChannel <- struct{}{}:
	case <-m.done:
	}
	<-m.done
}
