package chain

import (
	"encoding/hex"
	"fmt"
	"gochain/internal/crypto"
	"strings"
)

func (h *BlockHeader) headerBytesWithoutHash() []byte {
	// 注意：hash 不参与自身 hash 计算
	s := fmt.Sprintf("%d|%s|%s|%d|%d|%d",
		h.Height, h.PreviousHash, h.MerkleRoot, h.Timestamp, h.Nonce, h.Difficulty)
	return []byte(s)
}

func CalculateHeaderHashHex(h *BlockHeader) string {
	return hex.EncodeToString(crypto.Sha256(h.headerBytesWithoutHash()))
}

func CheckPoW(hashHex string, difficulty uint32) bool {
	if difficulty == 0 {
		return true
	}
	prefix := strings.Repeat("0", int(difficulty))
	return strings.HasPrefix(hashHex, prefix)
}

func MineHeader(h *BlockHeader) {
	for {
		hashHex := CalculateHeaderHashHex(h)
		if CheckPoW(hashHex, h.Difficulty) {
			h.Hash = hashHex
			return
		}
		h.Nonce++
	}
}
