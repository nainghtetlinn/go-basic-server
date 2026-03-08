package utils

import (
	"crypto/rand"
	"math/big"
)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func GenerateShortCode() string {
	b := make([]byte, 6)
	charsetLen := big.NewInt(int64(len(charset)))
	for i := range b {
		n, err := rand.Int(rand.Reader, charsetLen)
		if err != nil {
			// Fallback or panic, but for our case, pseudo-random in failure is okay, though crypto/rand rarely fails
			panic("failed to read from crypto/rand")
		}
		b[i] = charset[n.Int64()]
	}

	return string(b)
}
