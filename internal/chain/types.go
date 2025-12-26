package chain

import "gochain/internal/crypto"

type BlockHeader struct {
	Height       uint32 `json:"height"`
	PreviousHash string `json:"previousHash"`
	MerkleRoot   string `json:"merkleRoot"`
	Timestamp    int64  `json:"timestamp"`
	Hash         string `json:"hash"`
	Nonce        uint32 `json:"nonce"`
	Difficulty   uint32 `json:"difficulty"`
}

type Block struct {
	Header BlockHeader     `json:"header"`
	Txs    []Transaction   `json:"txs"`
}

type Transaction struct {
	From      string          `json:"from"`      // address; coinbase: ""
	To        string          `json:"to"`
	Value     uint32          `json:"value"`
	Timestamp int64           `json:"timestamp"`
	PubKey    string          `json:"pubKey"`    // base64
	Sig       *crypto.Signature `json:"sig,omitempty"`
	Hash      string          `json:"hash"`
	IsCoinbase bool           `json:"isCoinbase"`
}
