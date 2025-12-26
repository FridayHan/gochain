package crypto

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
)

type Wallet struct {
	Address    string `json:"address"`
	PublicKey  string `json:"publicKey"`  // base64(elliptic.Marshal)
	PrivateKey string `json:"privateKey"` // base64(D || X || Y), demo only
}

func GenerateWallet() (*Wallet, error) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	pubBytes := elliptic.Marshal(elliptic.P256(), priv.PublicKey.X, priv.PublicKey.Y)
	addr := AddressFromPub(pubBytes)

	privBytes := encodePriv(priv)
	return &Wallet{
		Address:    addr,
		PublicKey:  base64.StdEncoding.EncodeToString(pubBytes),
		PrivateKey: base64.StdEncoding.EncodeToString(privBytes),
	}, nil
}

func AddressFromPub(pub []byte) string {
	h := sha256.Sum256(pub)
	// 简化地址：取前 20 字节
	return hex.EncodeToString(h[:20])
}

func (w *Wallet) PubBytes() ([]byte, error) {
	return base64.StdEncoding.DecodeString(w.PublicKey)
}

func (w *Wallet) PrivKey() (*ecdsa.PrivateKey, error) {
	b, err := base64.StdEncoding.DecodeString(w.PrivateKey)
	if err != nil {
		return nil, err
	}
	return decodePriv(b)
}

func (w *Wallet) MarshalJSONPretty() ([]byte, error) {
	return json.MarshalIndent(w, "", "  ")
}

// --- 签名/验签 ---

type Signature struct {
	R string `json:"r"` // hex
	S string `json:"s"` // hex
}

func Sign(priv *ecdsa.PrivateKey, msgHash []byte) (*Signature, error) {
	r, s, err := ecdsa.Sign(rand.Reader, priv, msgHash)
	if err != nil {
		return nil, err
	}
	return &Signature{R: r.Text(16), S: s.Text(16)}, nil
}

func Verify(pub *ecdsa.PublicKey, msgHash []byte, sig *Signature) bool {
	r := new(big.Int)
	s := new(big.Int)
	r.SetString(sig.R, 16)
	s.SetString(sig.S, 16)
	return ecdsa.Verify(pub, msgHash, r, s)
}

func PubKeyFromBytes(pubBytes []byte) (*ecdsa.PublicKey, error) {
	x, y := elliptic.Unmarshal(elliptic.P256(), pubBytes)
	if x == nil || y == nil {
		return nil, errors.New("invalid public key bytes")
	}
	return &ecdsa.PublicKey{Curve: elliptic.P256(), X: x, Y: y}, nil
}

// --- 私钥编码（演示用，不要用于生产） ---
// 格式：D(32 bytes) || X(32) || Y(32)
func encodePriv(priv *ecdsa.PrivateKey) []byte {
	d := priv.D.FillBytes(make([]byte, 32))
	x := priv.PublicKey.X.FillBytes(make([]byte, 32))
	y := priv.PublicKey.Y.FillBytes(make([]byte, 32))
	out := make([]byte, 0, 96)
	out = append(out, d...)
	out = append(out, x...)
	out = append(out, y...)
	return out
}

func decodePriv(b []byte) (*ecdsa.PrivateKey, error) {
	if len(b) != 96 {
		return nil, errors.New("invalid private key bytes length")
	}
	d := new(big.Int).SetBytes(b[:32])
	x := new(big.Int).SetBytes(b[32:64])
	y := new(big.Int).SetBytes(b[64:96])

	pub := ecdsa.PublicKey{Curve: elliptic.P256(), X: x, Y: y}
	return &ecdsa.PrivateKey{PublicKey: pub, D: d}, nil
}
