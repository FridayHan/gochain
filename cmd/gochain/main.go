package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"gochain/internal/chain"
	"gochain/internal/crypto"
	p2p "gochain/internal/net"
	"gochain/internal/store"
)

const dataRootDefault = "data"

type NodeState struct {
	NodeID int
	DataRoot string
	ChainPath string
	PoolPath string
	WalletPath string

	BC chain.Blockchain
	Pool []chain.Transaction
	Wallet *crypto.Wallet
}

func loadOrInitState(nodeID int, dataRoot string) (*NodeState, error) {
	dir := store.NodeDir(dataRoot, nodeID)
	if err := store.EnsureDir(dir); err != nil { return nil, err }

	st := &NodeState{
		NodeID: nodeID,
		DataRoot: dataRoot,
		ChainPath: dir + "/chain.json",
		PoolPath: dir + "/mempool.json",
		WalletPath: dir + "/wallet.json",
	}

	// chain
	var bc chain.Blockchain
	if _, err := os.Stat(st.ChainPath); os.IsNotExist(err) {
		bc = chain.NewGenesisChain()
		if err := store.WriteJSON(st.ChainPath, bc); err != nil { return nil, err }
	} else {
		if err := store.ReadJSON(st.ChainPath, &bc); err != nil { return nil, err }
	}
	st.BC = bc

	// pool
	var pool []chain.Transaction
	if _, err := os.Stat(st.PoolPath); os.IsNotExist(err) {
		pool = []chain.Transaction{}
		if err := store.WriteJSON(st.PoolPath, pool); err != nil { return nil, err }
	} else {
		if err := store.ReadJSON(st.PoolPath, &pool); err != nil { return nil, err }
	}
	st.Pool = pool

	// wallet optional
	var w crypto.Wallet
	if _, err := os.Stat(st.WalletPath); err == nil {
		if err := store.ReadJSON(st.WalletPath, &w); err == nil {
			st.Wallet = &w
		}
	}

	return st, nil
}

func (s *NodeState) saveChain() error { return store.WriteJSON(s.ChainPath, s.BC) }
func (s *NodeState) savePool() error { return store.WriteJSON(s.PoolPath, s.Pool) }
func (s *NodeState) saveWallet() error { 
	if s.Wallet == nil { return nil }
	return store.WriteJSON(s.WalletPath, s.Wallet)
}

func main() {
	if len(os.Args) < 2 {
		usage()
		return
	}

	switch os.Args[1] {
	case "start":
		cmdStart(os.Args[2:])
	case "wallet":
		cmdWallet(os.Args[2:])
	case "send":
		cmdSend(os.Args[2:])
	case "mine":
		cmdMine(os.Args[2:])
	default:
		usage()
	}
}

func usage() {
	fmt.Println(`gochain commands:
  start  --id N --http :8001 --peers :8002,:8003 --difficulty 4
  wallet --id N [--show]
  send   --id N --to <addr> --value 3
  mine   --id N
`)
}

func cmdStart(args []string) {
	fs := flag.NewFlagSet("start", flag.ExitOnError)
	id := fs.Int("id", 1, "node id")
	httpAddr := fs.String("http", ":8001", "http listen addr")
	peersStr := fs.String("peers", "", "comma separated peers, e.g. :8002,:8003")
	diff := fs.Uint("difficulty", 4, "pow difficulty (hex leading zeros)")
	dataRoot := fs.String("data", dataRootDefault, "data root dir")
	fs.Parse(args)

	st, err := loadOrInitState(*id, *dataRoot)
	if err != nil { log.Fatal(err) }

	peers := []string{}
	if *peersStr != "" {
		for _, p := range strings.Split(*peersStr, ",") {
			p = strings.TrimSpace(p)
			if p != "" { peers = append(peers, p) }
		}
	}
	node := p2p.NewNode(*id, *httpAddr, peers)

	node.GetChain = func() chain.Blockchain { return st.BC }
	node.SetChain = func(bc chain.Blockchain) error {
		// validate
		if err := chain.ValidateChainFull(bc.Blocks); err != nil { return err }
		st.BC = bc
		return st.saveChain()
	}
	node.GetPool = func() []chain.Transaction { return st.Pool }
	node.SetPool = func(p []chain.Transaction) error {
		st.Pool = p
		return st.savePool()
	}

	node.OnNewTx = func(tx chain.Transaction) error {
		// validate against chain + current pool
		if err := chain.ValidateTxAgainstChainAndPool(&tx, st.BC.Blocks, st.Pool); err != nil {
			return err
		}
		// dedup
		for _, t := range st.Pool {
			if t.Hash == tx.Hash { return nil }
		}
		st.Pool = append(st.Pool, tx)
		if err := st.savePool(); err != nil { return err }
		log.Printf("[node%d] accepted tx %s\n", st.NodeID, tx.Hash[:10])
		return nil
	}

	node.OnNewBlock = func(b chain.Block) error {
		// accept sequential blocks; if longer chain is needed, client can sync
		if err := st.BC.AddBlock(&b); err != nil {
			return err
		}
		// remove included txs from pool
		included := map[string]bool{}
		for _, tx := range b.Txs {
			included[tx.Hash] = true
		}
		newPool := make([]chain.Transaction, 0, len(st.Pool))
		for _, tx := range st.Pool {
			if !included[tx.Hash] {
				newPool = append(newPool, tx)
			}
		}
		st.Pool = newPool
		_ = st.savePool()
		_ = st.saveChain()
		log.Printf("[node%d] accepted block height=%d hash=%s\n", st.NodeID, b.Header.Height, b.Header.Hash[:10])
		return nil
	}

	// sync after start in goroutine (so server ready)
	go func() {
		// set difficulty preference (only affects mining)
		_ = diff
		node.HandshakeAndSync()
	}()

	log.Fatal(node.StartHTTPServer())
}

func cmdWallet(args []string) {
	fs := flag.NewFlagSet("wallet", flag.ExitOnError)
	id := fs.Int("id", 1, "node id")
	show := fs.Bool("show", false, "show wallet")
	dataRoot := fs.String("data", dataRootDefault, "data root dir")
	fs.Parse(args)

	st, err := loadOrInitState(*id, *dataRoot)
	if err != nil { log.Fatal(err) }

	if *show {
		if st.Wallet == nil {
			log.Fatal("no wallet; run wallet --id N to create")
		}
		b, _ := st.Wallet.MarshalJSONPretty()
		fmt.Println(string(b))
		return
	}

	w, err := crypto.GenerateWallet()
	if err != nil { log.Fatal(err) }
	st.Wallet = w
	if err := st.saveWallet(); err != nil { log.Fatal(err) }
	b, _ := w.MarshalJSONPretty()
	fmt.Println(string(b))
}

func cmdSend(args []string) {
	fs := flag.NewFlagSet("send", flag.ExitOnError)
	id := fs.Int("id", 1, "node id")
	to := fs.String("to", "", "to address")
	val := fs.Uint("value", 1, "value")
	peer := fs.String("peer", "", "broadcast peer base url (default http://localhost:<http>)")
	httpAddr := fs.String("http", ":8001", "local http addr (used to infer default peer)")
	dataRoot := fs.String("data", dataRootDefault, "data root dir")
	fs.Parse(args)

	if *to == "" { log.Fatal("--to required") }

	st, err := loadOrInitState(*id, *dataRoot)
	if err != nil { log.Fatal(err) }
	if st.Wallet == nil { log.Fatal("no wallet; run wallet --id N first") }

	tx, err := chain.NewSignedTx(st.Wallet, *to, uint32(*val))
	if err != nil { log.Fatal(err) }

	// local validate and add to pool
	if err := chain.ValidateTxAgainstChainAndPool(tx, st.BC.Blocks, st.Pool); err != nil { log.Fatal(err) }
	st.Pool = append(st.Pool, *tx)
	_ = st.savePool()

	// broadcast
	base := *peer
	if base == "" {
		base = "http://localhost" + *httpAddr
	}
	node := p2p.NewNode(*id, *httpAddr, []string{base})
	node.BroadcastTx(*tx)

	fmt.Printf("tx sent: %s\n", tx.Hash)
}

func cmdMine(args []string) {
	fs := flag.NewFlagSet("mine", flag.ExitOnError)
	id := fs.Int("id", 1, "node id")
	difficulty := fs.Uint("difficulty", 4, "pow difficulty (hex leading zeros)")
	reward := fs.Uint("reward", 10, "coinbase reward")
	httpAddr := fs.String("http", ":8001", "local http addr (used only for broadcast peer if set)")
	peersStr := fs.String("peers", "", "comma separated peers for broadcasting, e.g. :8002,:8003")
	dataRoot := fs.String("data", dataRootDefault, "data root dir")
	fs.Parse(args)

	st, err := loadOrInitState(*id, *dataRoot)
	if err != nil { log.Fatal(err) }
	if st.Wallet == nil { log.Fatal("no wallet; run wallet --id N first") }

	cfg := chain.MinerConfig{Difficulty: uint32(*difficulty), CoinbaseReward: uint32(*reward)}
	b, _, err := chain.MineBlock(&st.BC, st.Pool, st.Wallet.Address, cfg)
	if err != nil { log.Fatal(err) }
	if err := st.BC.AddBlock(b); err != nil { log.Fatal(err) }

	// clear pool (remove included)
	included := map[string]bool{}
	for _, tx := range b.Txs { included[tx.Hash] = true }
	newPool := make([]chain.Transaction, 0, len(st.Pool))
	for _, tx := range st.Pool {
		if !included[tx.Hash] { newPool = append(newPool, tx) }
	}
	st.Pool = newPool

	_ = st.saveChain()
	_ = st.savePool()

	// broadcast block to peers
	peers := []string{}
	if *peersStr != "" {
		for _, p := range strings.Split(*peersStr, ",") {
			p = strings.TrimSpace(p)
			if p != "" { peers = append(peers, p) }
		}
	}
	node := p2p.NewNode(*id, *httpAddr, peers)
	node.BroadcastBlock(*b)

	fmt.Printf("mined block height=%d hash=%s txs=%d\n", b.Header.Height, b.Header.Hash, len(b.Txs))
}
