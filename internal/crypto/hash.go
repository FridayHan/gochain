package crypto

import (
	"crypto/sha256"
	"encoding/hex"
)

func Sha256(data []byte) []byte {
	h := sha256.Sum256(data)
	return h[:]
}

func Sha256Hex(data []byte) string {
	return hex.EncodeToString(Sha256(data))
}
