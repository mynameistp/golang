# homework-05：区块链读写（Sepolia 测试网）

使用 `go-ethereum` 的 `ethclient` 连接 Infura 提供的 Sepolia 测试网络，实现两件事：

- **查询区块**：按区块号拉取区块，输出区块哈希、时间戳、交易数量等信息
- **发送交易**：构造一笔 ETH 转账交易，签名后广播到网络，并输出交易哈希

## 一、环境搭建

### 1. Go 语言环境

```bash
go version        # 需要 Go 1.22+（代码用到了 range over int）
go env GOPROXY   # 国内建议 goproxy.cn
```

### 2. go-ethereum 库

```bash
cd lesson-04/homework-05
go mod tidy       # 拉取并整理依赖
```

`go.mod` 里：

```
github.com/ethereum/go-ethereum v1.17.12
```

### 3. 注册 Infura 账户，获取 Sepolia API Key

1. 打开 <https://app.infura.io> 注册 / 登录
2. 右上角 **Create a new Web3 project** → 选 **Ethereum - Sepolia**
3. 复制 **Project ID**（形如 `3b94dad5349749a1b54ff9420c179af6`），拼成 RPC 地址：

   ```
   https://sepolia.infura.io/v3/<Project ID>
   ```

### 4. 配置环境变量

```bash
export ETH_RPC_URL="https://sepolia.infura.io/v3/<Project ID>"
export SENDER_PRIVATE_KEY="<发送方私钥 hex，不带 0x>"
```

- `ETH_RPC_URL`：Infura 的 RPC 地址。**不要把它写死在代码里提交到 git**（仓库根目录 `.gitignore` 已忽略 `.env`）
- `SENDER_PRIVATE_KEY`：发送方账户私钥，只用于 **Sepolia 测试网**，切勿使用主网私钥

### 5. 准备测试币

新导入的账户在 Sepolia 上余额为 0，先领测试 ETH：

- Infura 官方水龙头：<https://www.infura.io/tools/sepolia-faucet>
- 备选：<https://sepoliafaucet.com>

领完等几个区块确认，余额到账后再做转账（否则会打印 `insufficient balance`）。

### 5.1 用什么私钥？三个来源任选其一

`SENDER_PRIVATE_KEY` 就是**你在 Sepolia 上那个账户的私钥**（它和「有 Sepolia 余额的地址」是同一个账户的两面）。来源：

1. **MetaMask**（最常用）：MetaMask → 新建账户 → 账户详情 → **导出私钥** → 复制那串 64 位 hex（不带 `0x`）。
   注意 MetaMask 的「测试网账户」和「主网账户」是两套，但**同一把私钥在哪个网络都是同一个地址**。
2. **本程序生成**（离线、不依赖浏览器扩展）：

   ```bash
   go run . --op newkey
   ```

   直接打印一对新地址 + 私钥，然后拿地址去水龙头领币。
3. **命令行工具**：装了 Foundry 就 `cast wallet new`；装了 geth 就 `geth account new`（生成的是 keystore 文件，不是 hex 私钥）。

> 私钥只放环境变量，别写进源码、别提交 git；**永远别拿主网私钥在测试网试**。

## 二、查询区块

```bash
go run . --op query --number 12345
```

输出示例：

```
==============================================
Block:12345
==============================================
Number           : 12345
Hash           : 0xe075a97d10289e9409a1a82896b27f8a5b07f1102f6f783a2d705fb42933873b
Parent Hash           : 0x98aa469f985f76daf064715a8581c160b648b871c3226768f88dbadb436eb7c1
Time           : 2021-10-23T12:35:21+08:00
Gas Used           : 0(0.00)
Gas Limit           : 30000000
Tx Count           : 0
State Root   : 0x732876b9fc2bd5cedb3fed3e613d81b1a8b49f0f1fed161771a9b226298975f0
Tx Root      : 0x56e81f171bcc55a6ff8345e692c0f86e5b48e01b996cadc001622fb5e363b421
Receipt Root : 0x56e81f171bcc55a6ff8345e692c0f86e5b48e01b996cadc001622fb5e363b421
Conibase       : 0x2f14582947E292a2eCd20C430B46f2d27CFE213c
==============================================
```

区块查询带重试（最多 3 次，指数退避），避免节点偶发超时。

## 三、发送交易

```bash
go run . --op transfer --to 0x<receiver address> --amount 0.01
```

流程：

1. 从 `SENDER_PRIVATE_KEY` 解析私钥 → 推导发送方地址（`crypto.PubkeyToAddress`）
2. `ChainID` 取链 ID、`PendingNonceAt` 取 nonce
3. EIP-1559 费用：`GasTipCap = SuggestGasTipCap`，`GasFeeCap = baseFee * 2 + GasTipCap`
4. `Gas` 用 `EstimateGas` 估算（不能写死 21000，见下面「gas limit 不能写死 21000」）
5. 金额换算：`big.Rat` 精确解析十进制 ETH → wei（1 ETH = 1e18 wei），避免 float64 丢精度
6. 余额校验：余额 < 金额 + 手续费时直接报错
7. `types.NewTx` + `types.NewLondonSigner` 签名 → `SendTransaction` 广播

输出示例：

```
===== Transaction Send =====
From                 : 0x...
To                   : 0x...
Value                : 0.010000 ETH (10000000000000000 Wei)
Gas Limit            : 21000
Gas Tip Cap          : ... Wei
Gas Fee Cap          : ... Wei
Nonce                : 12
Tx Hash              : 0x...
  等待交易被打包进区块（receipt 里才有区块号和执行状态）...
Block Number         : 12429401
Block Hash           : 0x...
Gas Used             : 21000
Effective Gas Price  : ... Wei
Status               : 1 (success)
 转账成功，0.010000 ETH 已到账 0x...
```

交易哈希可以在 <https://sepolia.etherscan.io/tx/0x...> 查到，能看到它被打包进了哪个区块。

### 两道保护

1. **发送前检查收款方**：普通 EOA 的链上 code 是 `0x`。如果收款方是合约（尤其是 **EIP-7702 委托账户**，code 以 `0xef0100` 开头），程序会打印警告 —— 普通 ETH 转账会执行对方合约的逻辑，很可能 revert。建议改用普通 EOA 收款，或先用小额试。
2. **发送后等待上链**：广播后交易先在 mempool 里 pending，被打包进区块才有 receipt。程序会轮询 receipt（最多 3 分钟）并直接打印 `Block Number` 和 `Status`：

   - `Status: 1 (success)` → 转账成功
   - `Status: 0 (failed / reverted)` → 交易已上链但执行失败：**gas 已从发送方扣除，转账金额原路退回**

## 四、常见问题

| 现象 | 原因 | 处理 |
| --- | --- | --- |
| `failed to fetch block ...: not found` | 查的区块号还没挖出来（Sepolia 约 12 秒一个块） | 等十几秒再跑，或查已出块 |
| 交易 `Status: Fail` / `out of gas` | **gas limit 不够**：21000 只是普通转账的内置 gas | 见下面「gas limit 不能写死 21000」 |
| 交易长时间 pending | 优先级过低 | 已加 1 gwei 的 tip 下限；仍不行就等下一个块 |
| `insufficient balance` | 地址没领测试币 | 去水龙头领币 |

### gas limit 不能写死 21000

Sepolia 已启用 EIP-8037 的 **state gas** 机制，不同收款方需要的 gas 差别巨大：

| 收款方类型 | 需要的 gas | 说明 |
| --- | --- | --- |
| 已存在且有余额的地址 | 21,000 | 21000 内置 gas + 9000 calldata(空) 基础 |
| **全新账户**（nonce=0、balance=0、账户还不存在） | **约 204,600** | 首次给一个不存在的账户转钱要额外付 `AccountCreationSize(120) × CostPerStateByte(1530) = 183,600` 的 state gas |
| EIP-7702 委托账户 | 约 24,393 | 委托处理有额外开销 |

只给 21000 → `out of gas` → 交易 revert → **gas 全部烧掉（21000），转账金额原路退回**。所以程序里用 `client.EstimateGas` 估算并留 20% 余量，而不是写死 21000。

## 五、测试

```bash
go test ./...                                   # 纯单测（金额换算、wei 展示）
ETH_RPC_URL="https://sepolia.infura.io/v3/<KEY>" \
ETH_TEST_TX_HASH="0x<某笔已上链交易的hash>" \
go test -run TestWaitForReceiptLive -v ./...    # 联网验证 receipt 轮询
```

## 六、注意事项

- Infura 的 Project ID 等同于账号密钥，别提交到 git
- 私钥只放环境变量，别写进源码
- `--amount` 用字符串 + `big.Rat` 解析：0.29 ETH 不会因 float64 精度被截成 `289999999999999980 wei`
- 本目录下的 `homework-05` 是编译产物，已在 `.gitignore` 中忽略
- **别用主网私钥在测试网试**：私钥与网络无关，同一把钥匙在主网对应同一个地址
