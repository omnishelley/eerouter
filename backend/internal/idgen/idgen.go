// Package idgen produces random identifiers: virtual API keys, request ids,
// session tokens and record UUIDs.
package idgen

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

const base62 = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

// APIKey returns a virtual account key: "ee-" + 32 random base62 characters.
func APIKey() string {
	return "ee-" + randomBase62(32)
}

// randomBase62 draws uniformly from the 62-character alphabet using rejection
// sampling (256 % 62 != 0, so naive modulo would bias the first characters).
func randomBase62(n int) string {
	out := make([]byte, 0, n)
	buf := make([]byte, n*2)
	for len(out) < n {
		if _, err := rand.Read(buf); err != nil {
			panic(fmt.Sprintf("crypto/rand unavailable: %v", err))
		}
		for _, b := range buf {
			if b >= 248 { // 248 = 4*62; reject the biased tail
				continue
			}
			out = append(out, base62[int(b)%62])
			if len(out) == n {
				break
			}
		}
	}
	return string(out)
}

// UUID returns a random RFC 4122 version 4 UUID.
func UUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Sprintf("crypto/rand unavailable: %v", err))
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// RequestID returns a compact request identifier such as "req_3f9a...".
func RequestID() string {
	var b [10]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Sprintf("crypto/rand unavailable: %v", err))
	}
	return "req_" + hex.EncodeToString(b[:])
}

// Token returns a random hex token of n bytes (2n characters).
func Token(nBytes int) string {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		panic(fmt.Sprintf("crypto/rand unavailable: %v", err))
	}
	return hex.EncodeToString(b)
}
