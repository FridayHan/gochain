package chain

import (
	"encoding/hex"
	"gochain/internal/crypto"
)

func MerkleRoot(txHashes []string) string {
	if len(txHashes) == 0 {
		return hex.EncodeToString(crypto.Sha256([]byte{}))
	}
	layer := make([][]byte, 0, len(txHashes))
	for _, h := range txHashes {
		b, err := hex.DecodeString(h)
		if err != nil {
			// 兜底：把字符串当 bytes
			b = []byte(h)
		}
		layer = append(layer, b)
	}
	for len(layer) > 1 {
		next := make([][]byte, 0, (len(layer)+1)/2)
		for i := 0; i < len(layer); i += 2 {
			left := layer[i]
			right := left
			if i+1 < len(layer) {
				right = layer[i+1]
			}
			combined := append(append([]byte{}, left...), right...)
			next = append(next, crypto.Sha256(combined))
		}
		layer = next
	}
	return hex.EncodeToString(layer[0])
}
