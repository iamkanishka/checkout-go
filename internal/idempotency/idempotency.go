// Package idempotency manages Cko-Idempotency-Key header injection.
package idempotency

import (
	"crypto/rand"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// eligiblePrefixes are POST path prefixes that require a Cko-Idempotency-Key,
// per the Checkout.com idempotency documentation.
var eligiblePrefixes = []string{
	"/payment-contexts",
	"/payments",
	"/transfers",
}

// Required returns true when method+path requires an idempotency key.
func Required(method, path string) bool {
	if method != http.MethodPost {
		return false
	}
	if i := strings.IndexByte(path, '?'); i >= 0 {
		path = path[:i]
	}
	for _, p := range eligiblePrefixes {
		if strings.HasPrefix(path, p) {
			return true
		}
	}
	return false
}

// NewKey returns a new RFC 4122 version-4 UUID string, optionally prefixed.
func NewKey(prefix string) string {
	id := newUUIDv4()
	if prefix != "" {
		return prefix + "-" + id
	}
	return id
}

func newUUIDv4() string {
	var b [16]byte
	if _, err := io.ReadFull(rand.Reader, b[:]); err != nil {
		// crypto/rand is unavailable — this should never happen on any
		// supported operating system. Panic rather than silently produce
		// a non-random key, which could cause idempotency collisions.
		panic("checkout/idempotency: crypto/rand unavailable: " + err.Error())
	}
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant 10xx
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
