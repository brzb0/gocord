package voice

import (
	"crypto/rand"
	"errors"
	"fmt"

	"golang.org/x/crypto/nacl/secretbox"
)

// Supported voice encryption mode (suffix nonce, the Discord default).
const ModeSuffix = "xsalsa20_poly1305_suffix"

// Key is a 32-byte voice encryption key from Session Description.
type Key = [32]byte

// KeyFromBytes validates a session-description key.
func KeyFromBytes(b []byte) (Key, error) {
	var k Key
	if len(b) != 32 {
		return k, fmt.Errorf("voice: bad key length %d", len(b))
	}
	copy(k[:], b)
	return k, nil
}

// Seal encrypts an RTP payload with a random 24-byte nonce suffix.
// out layout: header(12) | ciphertext | nonce(24).
// NOTE: despite the slice expression, the returned payload is a fresh
// heap allocation (secretbox needs its own output), so it is safe to
// retain after the call. Only the header aliases the input.
func Seal(dst, header, payload []byte, key *Key) ([]byte, error) {
	var nonce [24]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return nil, fmt.Errorf("voice: rand: %w", err)
	}
	dst = append(dst, header...)
	dst = secretbox.Seal(dst, payload, &nonce, key)
	return append(dst, nonce[:]...), nil
}

var errShortPacket = errors.New("voice: packet too short")

// Open decrypts a suffix-mode voice packet, returning header and payload
// views into buf (payload shares the backing array: copy to retain).
func Open(buf []byte, key *Key) (header, payload []byte, err error) {
	if len(buf) < 12+secretbox.Overhead+24 {
		return nil, nil, errShortPacket
	}
	header = buf[:12]
	box := buf[12 : len(buf)-24]
	var nonce [24]byte
	copy(nonce[:], buf[len(buf)-24:])
	out, ok := secretbox.Open(nil, box, &nonce, key)
	if !ok {
		return nil, nil, errors.New("voice: decryption failed")
	}
	return header, out, nil
}
