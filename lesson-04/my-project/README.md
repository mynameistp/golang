# Counter 计数合约（Foundry）

一个可增减、可重置、带上限保护的计数合约，配套单元测试与部署脚本。

## 合约接口

`src/Counter.sol` — `contract Counter`

| 成员 | 说明 |
|---|---|
| `constructor(uint256 initialValue, uint256 maxValue)` | 部署时设定初始值与上限，`initialValue` 不得超过 `maxValue` |
| `number() → uint256` | 当前计数值（public 变量自动生成 getter） |
| `maxNumber() → uint256` | 计数值上限（immutable） |
| `increment()` | 加一 |
| `incrementBy(uint256 amount)` | 增加指定数量，`amount` 必须大于 0 |
| `decrement()` | 减一，为 0 时 revert |
| `setNumber(uint256 newNumber)` | 直接设置，不得超过上限 |
| `reset()` | 重置为 0 |

事件：`NumberIncremented`、`NumberDecremented`、`NumberSet`、`NumberReset`（前两个事件的 `newNumber` 带 indexed 主题）。

自定义错误：`CounterOverflow(current, max)`、`CounterUnderflow()`。

## 测试

```shell
$ forge test
```

21 个用例全部通过：初始状态、增删改重置、越界与下溢回滚、事件触发、4 个 fuzz 用例。

## 部署

`script/Counter.s.sol` — 通过环境变量 `INIT_VALUE` / `MAX_VALUE` 定制初始值与上限（默认 `0` / `1000`）：

```shell
$ INIT_VALUE=0 MAX_VALUE=1000 \
  forge script script/Counter.s.sol:CounterScript \
  --rpc-url <your_rpc_url> --private-key <your_private_key>
```

> 私钥与 RPC 地址只从环境变量传入，不要写进源码或提交进仓库。

## Go 部署 + 交互脚本

`bindings/cmd/deploy/main.go` —— 用 abigen 生成的 Go 绑定直接部署并操作合约。

> `script/` 只放 Solidity 部署脚本（Foundry 约定）；Go 程序属于 `bindings` 这个 module，放 `bindings/cmd/` 下。

**改配置**：打开 `bindings/cmd/deploy/main.go` 顶部「部署网络地址与私钥」两处常量即可；
命令行 `-rpc` / `-key` 与环境变量 `ETH_RPC_URL` / `SENDER_PRIVATE_KEY` 优先级更高。

```shell
# 部署一个新合约，然后读 → 加一 → 拉事件
$ cd bindings && go run ./cmd/deploy

# 连接已有合约，只读 / 写 / 拉事件
$ go run ./cmd/deploy -attach 0x<合约地址>

# 持续监听 NumberIncremented 事件
$ go run ./cmd/deploy -watch
```

| 参数 | 默认 | 说明 |
|---|---|---|
| `-rpc` | 文件顶部常量 / `ETH_RPC_URL` | RPC 地址 |
| `-key` | 文件顶部常量 / `SENDER_PRIVATE_KEY` | 部署者私钥 |
| `-attach` | 空 | 已有合约地址；给了就不部署 |
| `-init` | `0` | 初始计数值 |
| `-max` | `1000` | 计数值上限 |
| `-watch` | `false` | 持续监听事件 |

本机对 anvil 实测输出：

```
已连接 http://127.0.0.1:8545  chainID=31337  部署者=0xf39F...
部署交易已发出: 0x5f538c05...
合约地址: 0x5FbDB2315678afecb367f032d93F642f64180aa3
部署区块: 1   gasUsed: 407017
当前 number = 0   maxNumber = 1000
increment 后 number = 1   gasUsed = 45181
[事件] newNumber=1 amount=1 block=2 tx=0x12c6b478...
```

> ⚠️ 真实网络私钥不要提交进仓库。
> `bindings/` 是独立 Go module，`my-project/go.work` 用 `use ./bindings` 挂载；若重新 `go work init` 记得保留这一行。

---

## Foundry

**Foundry is a blazing fast, portable and modular toolkit for Ethereum application development written in Rust.**

Foundry consists of:

- **Forge**: Ethereum testing framework (like Truffle, Hardhat and DappTools).
- **Cast**: Swiss army knife for interacting with EVM smart contracts, sending transactions and getting chain data.
- **Anvil**: Local Ethereum node, akin to Ganache, Hardhat Network.
- **Chisel**: Fast, utilitarian, and verbose solidity REPL.

## Documentation

https://book.getfoundry.sh/

## Usage

### Build

```shell
$ forge build
```

### Test

```shell
$ forge test
```

### Format

```shell
$ forge fmt
```

### Gas Snapshots

```shell
$ forge snapshot
```

### Anvil

```shell
$ anvil
```

### Deploy

```shell
$ forge script script/Counter.s.sol:CounterScript --rpc-url <your_rpc_url> --private-key <your_private_key>
```

### Cast

```shell
$ cast <subcommand>
```

### Help

```shell
$ forge --help
$ anvil --help
$ cast --help
```
