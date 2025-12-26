# gochain

## 1. 目录结构

- `cmd/gochain/`：主程序（CLI）
- `internal/chain/`：区块、交易、PoW、Merkle、链验证、状态计算
- `internal/crypto/`：ECDSA(P-256) 钱包、签名、地址派生、哈希
- `internal/net/`：HTTP P2P（区块同步、交易同步、握手/加 peer）
- `internal/store/`：文件持久化（每个节点一个数据目录）
- `data/`：默认数据根目录（运行后会生成 `data/node_<id>/...`）

---

## 2. 编译

需要 Go 1.22+。

```bash
cd gochain
go mod tidy
go build -o gochain ./cmd/gochain
```

---

## 3. 运行（3 节点示例）

### 3.1 启动 3 个节点（不同端口 + 不同数据目录）

终端 A（node1）：
```bash
./gochain start --id 1 --http :8001 --peers :8002,:8003 --difficulty 4
```

终端 B（node2）：
```bash
./gochain start --id 2 --http :8002 --peers :8001,:8003 --difficulty 4
```

终端 C（node3）：
```bash
./gochain start --id 3 --http :8003 --peers :8001,:8002 --difficulty 4
```

> 第一次启动时会自动创建 Genesis 区块，并在 `data/node_<id>/` 下落盘。

### 3.2 为某个节点创建钱包（生成 ECDSA 密钥）

```bash
./gochain wallet --id 1
./gochain wallet --id 2
./gochain wallet --id 3
```

钱包会保存到：`data/node_<id>/wallet.json`，其中包含：
- `address`（由公钥哈希得到的简化地址）
- `publicKey`（base64）
- `privateKey`（base64，演示项目用于本地保存）

### 3.3 挖矿（产生 coinbase + 打包交易池）

```bash
./gochain mine --id 1
```

- 该命令会读取 node1 的 mempool，创建 coinbase 交易（奖励给 node1 地址），计算 Merkle Root，并进行 PoW（通过 `nonce` 搜索满足难度的 hash 前缀 0）。
- 成功后：
  - 追加新区块到本地区块链
  - 广播给 peers（区块同步）

### 3.4 发起交易（签名 + 广播到交易池）

先查看 node2 地址：
```bash
./gochain wallet --id 2 --show
```

然后从 node1 向 node2 转账：
```bash
./gochain send --id 1 --to <node2_address> --value 3
```

- 交易会被 node1 签名，并广播给 peers；各节点会进行签名与余额校验，合格则进入 mempool。

### 3.5 查看链与交易池

```bash
curl http://localhost:8001/chain
curl http://localhost:8001/mempool
curl http://localhost:8001/latest
```

---

## 4. 设计要点

- **数据结构**：区块头 `BlockHeader` + 链式结构（区块序列）+ 交易列表（含 coinbase）+ 交易池 mempool
- **密码与编码**：SHA-256；Merkle Root；ECDSA(P-256) 生成公私钥、签名与验签；地址为 `sha256(pubkey)` 取前 20 字节
- **存储**：每节点数据目录隔离（`data/node_<id>/`），链与 mempool 与钱包分别落盘
- **共识 PoW**：非竞争模式（命令触发挖矿），最长链原则（当前实现为“更长就替换”）
- **网络**：HTTP P2P；区块/交易广播；启动握手拉取对方链用于同步
- **CLI**：`start / wallet / send / mine` 四类指令；支持 `--difficulty`、`--peers`

---

## 5. 独特设计

- 节点启动时进行 `handshake + chain sync`，自动拉齐最长链
- 交易在进入 mempool 前进行“**签名有效 + 余额充足**”校验（余额由链上状态计算得到）
- 区块验真包括：`prevHash` 连续性、`merkleRoot`、`pow`、`tx validity`
