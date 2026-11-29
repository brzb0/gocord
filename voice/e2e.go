package voice

import (
	"crypto/rand"
	"errors"
	"sync"

	"golang.org/x/crypto/chacha20poly1305"
)

// Note: E2E provides confidentiality but no replay protection or key
// rotation protocol; rotate keys out of band and tolerate reordered
// duplicates at the application layer.
//
// E2E is an application-layer end-to-end encryption envelope for voice
// and video payloads. It is independent of Discord transport encryption
// (and of DAVE): frames are sealed with a group key before they reach
// the transport, so the server only ever sees ciphertext it cannot open.
//
// Wire format: keyID(1) | nonce(24) | ciphertext+tag.
// Standard Discord clients cannot decode E2E streams; use it bot-to-bot
// or with custom clients that share the group key out of band.
type E2E struct {
	mu     sync.RWMutex
	keys   map[byte]*[32]byte
	active byte
}

// NewE2E creates an empty group. Add keys with AddKey first.
func NewE2E() *E2E { return &E2E{keys: map[byte]*[32]byte{}} }

// AddKey registers a 32-byte group key under an ID.
func (e *E2E) AddKey(id byte, raw []byte) error {
	if len(raw) != 32 {
		return errors.New("voice/e2e: key must be 32 bytes")
	}
	var k [32]byte
	copy(k[:], raw)
	e.mu.Lock()
	defer e.mu.Unlock()
	e.keys[id] = &k
	return nil
}

// SetActive selects the key used for sealing.
func (e *E2E) SetActive(id byte) error {
	e.mu.RLock()
	_, ok := e.keys[id]
	e.mu.RUnlock()
	if !ok {
		return errors.New("voice/e2e: unknown key id")
	}
	e.mu.Lock()
	e.active = id
	e.mu.Unlock()
	return nil
}

// Seal encrypts a frame with the active key.
func (e *E2E) Seal(plaintext []byte) ([]byte, error) {
	e.mu.RLock()
	k, ok := e.keys[e.active]
	id := e.active
	e.mu.RUnlock()
	if !ok {
		return nil, errors.New("voice/e2e: no active key")
	}
	aead, err := chacha20poly1305.NewX(k[:])
	if err != nil {
		return nil, err
	}
	var nonce [24]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return nil, err
	}
	out := make([]byte, 0, 1+24+len(plaintext)+16)
	out = append(out, id)
	out = append(out, nonce[:]...)
	return aead.Seal(out, nonce[:], plaintext, nil), nil
}

// Open decrypts a frame sealed by Seal.
func (e *E2E) Open(packet []byte) ([]byte, error) {
	if len(packet) < 1+24+16 {
		return nil, errors.New("voice/e2e: packet too short")
	}
	e.mu.RLock()
	k, ok := e.keys[packet[0]]
	e.mu.RUnlock()
	if !ok {
		return nil, errors.New("voice/e2e: unknown key id")
	}
	aead, err := chacha20poly1305.NewX(k[:])
	if err != nil {
		return nil, err
	}
	return aead.Open(nil, packet[1:25], packet[25:], nil)
}
