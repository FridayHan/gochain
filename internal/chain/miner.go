package chain

import (
	"errors"
	"time"
)

type MinerConfig struct {
	Difficulty uint32
	CoinbaseReward uint32
}

func MineBlock(bc *Blockchain, pool []Transaction, coinbaseTo string, cfg MinerConfig) (*Block, []Transaction, error) {
	if bc.Latest() == nil {
		return nil, pool, errors.New("no chain")
	}

	// coinbase
	cb, err := NewCoinbase(coinbaseTo, cfg.CoinbaseReward)
	if err != nil {
		return nil, pool, err
	}

	// 打包交易：coinbase + pool（过滤掉不合法的）
	txs := make([]Transaction, 0, 1+len(pool))
	txs = append(txs, *cb)

	accepted := make([]Transaction, 0, len(pool))
	for _, tx := range pool {
		tt := tx
		if err := ValidateTxAgainstChainAndPool(&tt, bc.Blocks, accepted); err != nil {
			continue
		}
		accepted = append(accepted, tt)
	}
	txs = append(txs, accepted...)

	// merkle root
	hashes := make([]string, 0, len(txs))
	for _, tx := range txs {
		hashes = append(hashes, tx.Hash)
	}

	h := BlockHeader{
		Height: bc.Height()+1,
		PreviousHash: bc.Latest().Header.Hash,
		MerkleRoot: MerkleRoot(hashes),
		Timestamp: time.Now().Unix(),
		Nonce: 0,
		Difficulty: cfg.Difficulty,
	}
	MineHeader(&h)
	b := &Block{Header: h, Txs: txs}
	return b, pool[len(accepted):], nil
}
