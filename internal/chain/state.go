package chain

import "errors"

// 余额模型：从 Genesis 开始顺序应用交易。
// coinbase 只增加 To 的余额；普通交易减少 From，增加 To。
func ComputeBalances(blocks []Block) map[string]int64 {
	bal := map[string]int64{}
	for _, b := range blocks {
		for _, tx := range b.Txs {
			if tx.IsCoinbase {
				bal[tx.To] += int64(tx.Value)
				continue
			}
			bal[tx.From] -= int64(tx.Value)
			bal[tx.To] += int64(tx.Value)
		}
	}
	return bal
}

func ValidateTxAgainstChain(tx *Transaction, blocks []Block) error {
	if err := tx.VerifySignature(); err != nil {
		return err
	}
	if tx.IsCoinbase {
		return nil
	}
	bal := ComputeBalances(blocks)
	if bal[tx.From] < int64(tx.Value) {
		return errors.New("insufficient balance")
	}
	return nil
}

func ValidateTxAgainstChainAndPool(tx *Transaction, blocks []Block, pool []Transaction) error {
	// 防止 pool 内重复扣款：把 pool 也先应用一遍再判断余额
	if err := tx.VerifySignature(); err != nil {
		return err
	}
	if tx.IsCoinbase {
		return nil
	}
	bal := ComputeBalances(blocks)
	for _, p := range pool {
		if p.IsCoinbase {
			continue
		}
		bal[p.From] -= int64(p.Value)
		bal[p.To] += int64(p.Value)
	}
	if bal[tx.From] < int64(tx.Value) {
		return errors.New("insufficient balance considering mempool")
	}
	return nil
}
