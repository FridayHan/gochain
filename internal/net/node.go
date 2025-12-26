package net

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"gochain/internal/chain"
)

type Node struct {
	ID int
	Addr string // ":8001"
	Peers map[string]bool
	Client *http.Client

	// state holders injected by main
	GetChain func() chain.Blockchain
	SetChain func(chain.Blockchain) error

	GetPool func() []chain.Transaction
	SetPool func([]chain.Transaction) error

	// callbacks
	OnNewBlock func(b chain.Block) error
	OnNewTx func(tx chain.Transaction) error
}

func NewNode(id int, addr string, peers []string) *Node {
	p := map[string]bool{}
	for _, x := range peers {
		x = strings.TrimSpace(x)
		if x == "" { continue }
		if !strings.HasPrefix(x, "http://") && !strings.HasPrefix(x, "https://") {
			x = "http://localhost" + x
		}
		p[x] = true
	}
	return &Node{
		ID: id,
		Addr: addr,
		Peers: p,
		Client: &http.Client{Timeout: 3 * time.Second},
	}
}

func (n *Node) peerList() []string {
	out := make([]string, 0, len(n.Peers))
	for k := range n.Peers {
		out = append(out, k)
	}
	return out
}

func (n *Node) BroadcastTx(tx chain.Transaction) {
	for peer := range n.Peers {
		go func(p string) {
			_ = postJSON(n.Client, p+"/p2p/tx", tx)
		}(peer)
	}
}

func (n *Node) BroadcastBlock(b chain.Block) {
	for peer := range n.Peers {
		go func(p string) {
			_ = postJSON(n.Client, p+"/p2p/block", b)
		}(peer)
	}
}

func (n *Node) HandshakeAndSync() {
	for peer := range n.Peers {
		// add self to peer
		_ = postJSON(n.Client, peer+"/peers/add", map[string]string{"peer": "http://localhost"+n.Addr})
	}
	// pull longest chain
	best := n.GetChain()
	for peer := range n.Peers {
		var remote chain.Blockchain
		if err := getJSON(n.Client, peer+"/chain", &remote); err != nil {
			continue
		}
		if len(remote.Blocks) > len(best.Blocks) {
			best = remote
		}
	}
	_ = n.SetChain(best)
	log.Printf("[node%d] sync done, height=%d, blocks=%d\n", n.ID, best.Height(), len(best.Blocks))
}

func (n *Node) StartHTTPServer() error {
	mux := http.NewServeMux()

	// status
	mux.HandleFunc("/peers", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, n.peerList())
	})
	mux.HandleFunc("/chain", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, n.GetChain())
	})
	mux.HandleFunc("/latest", func(w http.ResponseWriter, r *http.Request) {
		c := n.GetChain()
		lat := c.Latest()
		if lat == nil {
			http.Error(w, "no chain", 500); return
		}
		writeJSON(w, lat)
	})
	mux.HandleFunc("/mempool", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, n.GetPool())
	})

	// peer management
	mux.HandleFunc("/peers/add", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", 405); return
		}
		var req struct{ Peer string `json:"peer"` }
		if err := readJSON(r.Body, &req); err != nil {
			http.Error(w, err.Error(), 400); return
		}
		if req.Peer != "" {
			n.Peers[req.Peer] = true
		}
		writeJSON(w, map[string]any{"ok": true, "peers": n.peerList()})
	})

	// P2P receive tx
	mux.HandleFunc("/p2p/tx", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", 405); return
		}
		var tx chain.Transaction
		if err := readJSON(r.Body, &tx); err != nil {
			http.Error(w, err.Error(), 400); return
		}
		if n.OnNewTx != nil {
			if err := n.OnNewTx(tx); err != nil {
				http.Error(w, err.Error(), 400); return
			}
		}
		writeJSON(w, map[string]any{"ok": true})
	})

	// P2P receive block
	mux.HandleFunc("/p2p/block", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", 405); return
		}
		var b chain.Block
		if err := readJSON(r.Body, &b); err != nil {
			http.Error(w, err.Error(), 400); return
		}
		if n.OnNewBlock != nil {
			if err := n.OnNewBlock(b); err != nil {
				http.Error(w, err.Error(), 400); return
			}
		}
		writeJSON(w, map[string]any{"ok": true})
	})

	srv := &http.Server{
		Addr: n.Addr,
		Handler: mux,
	}
	log.Printf("[node%d] http listen %s\n", n.ID, n.Addr)
	return srv.ListenAndServe()
}

func postJSON(c *http.Client, url string, v any) error {
	b, _ := json.Marshal(v)
	req, _ := http.NewRequest(http.MethodPost, url, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.ReadAll(resp.Body)
	return nil
}

func getJSON(c *http.Client, url string, out any) error {
	resp, err := c.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return json.NewDecoder(resp.Body).Decode(out)
}

func readJSON(r io.Reader, v any) error {
	return json.NewDecoder(r).Decode(v)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}
