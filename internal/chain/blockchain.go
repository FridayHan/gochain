package chain

import (
	"errors"
	"time"
)

type Blockchain struct {
	Blocks []Block `json:"blocks"`
}

func NewGenesisChain() Blockchain {
	// Genesis: 空交易列表；hash 由 header 计算得到
	h := BlockHeader{
		Height: 0, PreviousHash: "", MerkleRoot: MerkleRoot(nil),
		Timestamp: time.Now().Unix(), Nonce: 0, Difficulty: 0,
	}
	h.Hash = CalculateHeaderHashHex(&h)
	return Blockchain{Blocks: []Block{{Header: h, Txs: []Transaction{}}}}
}

func (bc *Blockchain) Latest() *Block {
	if len(bc.Blocks) == 0 {
		return nil
	}
	return &bc.Blocks[len(bc.Blocks)-1]
}

func (bc *Blockchain) Height() uint32 {
	lat := bc.Latest()
	if lat == nil {
		return 0
	}
	return lat.Header.Height
}

func (bc *Blockchain) ValidateNewBlock(b *Block) error {
	lat := bc.Latest()
	if lat == nil {
		return errors.New("empty chain")
	}
	if b.Header.Height != lat.Header.Height+1 {
		return errors.New("height mismatch")
	}
	if b.Header.PreviousHash != lat.Header.Hash {
		return errors.New("previous hash mismatch")
	}

	// 1) merkle 校验
	hashes := make([]string, 0, len(b.Txs))
	for _, tx := range b.Txs {
		hashes = append(hashes, tx.Hash)
	}
	if MerkleRoot(hashes) != b.Header.MerkleRoot {
		return errors.New("invalid merkle root")
	}

	// 2) pow 校验
	expect := CalculateHeaderHashHex(&b.Header)
	if expect != b.Header.Hash {
		return errors.New("header hash mismatch")
	}
	if !CheckPoW(b.Header.Hash, b.Header.Difficulty) {
		return errors.New("invalid proof of work")
	}

	// 3) tx 校验（包含余额校验）
	// coinbase 数量限制：最多 1 个且必须在第一个
	coinbaseCount := 0
	for i := range b.Txs {
		tx := b.Txs[i]
		if tx.IsCoinbase {
			coinbaseCount++
			if i != 0 {
				return errors.New("coinbase must be first tx")
			}
			continue
		}
		if err := ValidateTxAgainstChain(&tx, bc.Blocks); err != nil {
			return err
		}
	}
	if coinbaseCount != 1 {
		return errors.New("block must contain exactly one coinbase tx")
	}

	return nil
}

func (bc *Blockchain) AddBlock(b *Block) error {
	if err := bc.ValidateNewBlock(b); err != nil {
		return err
	}
	bc.Blocks = append(bc.Blocks, *b)
	return nil
}

// 最长链原则（简化）：只要对方链更长且整体有效，就替换
func ValidateChainFull(blocks []Block) error {
	if len(blocks) == 0 {
		return errors.New("empty chain")
	}
	// genesis 允许 diff=0
	for i := 1; i < len(blocks); i++ {
		prev := blocks[i-1]
		cur := blocks[i]

		if cur.Header.Height != prev.Header.Height+1 {
			return errors.New("height mismatch in chain")
		}
		if cur.Header.PreviousHash != prev.Header.Hash {
			return errors.New("prev hash mismatch in chain")
		}
		expect := CalculateHeaderHashHex(&cur.Header)
		if expect != cur.Header.Hash {
			return errors.New("hash mismatch in chain")
		}
		if !CheckPoW(cur.Header.Hash, cur.Header.Difficulty) {
			return errors.New("pow invalid in chain")
		}
		hashes := make([]string, 0, len(cur.Txs))
		for _, tx := range cur.Txs {
			hashes = append(hashes, tx.Hash)
		}
		if MerkleRoot(hashes) != cur.Header.MerkleRoot {
			return errors.New("merkle invalid in chain")
		}
	}
	return nil
}

func (bc *Blockchain) MaybeReplace(newBlocks []Block) (bool, error) {
	if len(newBlocks) <= len(bc.Blocks) {
		return false, nil
	}
	if err := ValidateChainFull(newBlocks); err != nil {
		return false, err
	}
	bc.Blocks = newBlocks
	return true, nil
}
