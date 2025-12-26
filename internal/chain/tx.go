package chain

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"gochain/internal/crypto"
	"time"
)

func (tx *Transaction) calculateHash() (string, error) {
	// Hash 不包含 Sig，避免循环；也不包含 Hash 本身
	tmp := struct {
		From      string `json:"from"`
		To        string `json:"to"`
		Value     uint32 `json:"value"`
		Timestamp int64  `json:"timestamp"`
		PubKey    string `json:"pubKey"`
		IsCoinbase bool  `json:"isCoinbase"`
	}{
		From: tx.From, To: tx.To, Value: tx.Value, Timestamp: tx.Timestamp, PubKey: tx.PubKey, IsCoinbase: tx.IsCoinbase,
	}
	b, err := json.Marshal(tmp)
	if err != nil {
		return "", err
	}
	return crypto.Sha256Hex(b), nil
}

func NewCoinbase(to string, value uint32) (*Transaction, error) {
	tx := &Transaction{
		From: "", To: to, Value: value, Timestamp: time.Now().Unix(),
		PubKey: "", Sig: nil, IsCoinbase: true,
	}
	h, err := tx.calculateHash()
	if err != nil {
		return nil, err
	}
	tx.Hash = h
	return tx, nil
}

func NewSignedTx(fromWallet *crypto.Wallet, to string, value uint32) (*Transaction, error) {
	pubBytes, err := fromWallet.PubBytes()
	if err != nil {
		return nil, err
	}
	pubB64 := base64.StdEncoding.EncodeToString(pubBytes)
	tx := &Transaction{
		From: fromWallet.Address,
		To: to,
		Value: value,
		Timestamp: time.Now().Unix(),
		PubKey: pubB64,
		IsCoinbase: false,
	}
	h, err := tx.calculateHash()
	if err != nil {
		return nil, err
	}
	tx.Hash = h

	priv, err := fromWallet.PrivKey()
	if err != nil {
		return nil, err
	}
	sig, err := crypto.Sign(priv, mustHexDecode(h))
	if err != nil {
		return nil, err
	}
	tx.Sig = sig
	return tx, nil
}

func (tx *Transaction) VerifySignature() error {
	if tx.IsCoinbase {
		return nil
	}
	if tx.Sig == nil {
		return errors.New("missing signature")
	}
	pubBytes, err := base64.StdEncoding.DecodeString(tx.PubKey)
	if err != nil {
		return err
	}
	pub, err := crypto.PubKeyFromBytes(pubBytes)
	if err != nil {
		return err
	}
	// 地址绑定公钥（简化）
	if crypto.AddressFromPub(pubBytes) != tx.From {
		return errors.New("from address does not match pubkey")
	}
	ok := crypto.Verify(pub, mustHexDecodeBytes(tx.Hash), tx.Sig)
	if !ok {
		return errors.New("invalid signature")
	}
	return nil
}

func mustHexDecode(s string) []byte {
	return mustHexDecodeBytes(s)
}

func mustHexDecodeBytes(s string) []byte {
	out := make([]byte, 0, len(s)/2)
	for i := 0; i+1 < len(s); i += 2 {
		var v byte
		for j := 0; j < 2; j++ {
			c := s[i+j]
			var n byte
			switch {
			case '0' <= c && c <= '9':
				n = c - '0'
			case 'a' <= c && c <= 'f':
				n = c - 'a' + 10
			case 'A' <= c && c <= 'F':
				n = c - 'A' + 10
			default:
				n = 0
			}
			v = (v << 4) | n
		}
		out = append(out, v)
	}
	return out
}
