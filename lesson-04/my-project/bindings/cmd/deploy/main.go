// 命令 deploy_counter —— 用 abigen 生成的 Go 绑定部署并操作 Counter 合约。
//
// 用法：
//
//	go run .                        # 部署一个新合约，然后读 / 加一 / 看事件
//	go run . -attach 0x<地址>       # 连接已有合约，只读 / 写 / 看事件
//	go run . -watch                 # 部署后持续监听 NumberIncremented 事件
//
// 配置文件顶部的「部署网络地址与私钥」两处常量直接改即可；
// 命令行 -rpc / -key 与环境变量 ETH_RPC_URL / SENDER_PRIVATE_KEY 优先级更高。
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math/big"
	"os"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"

	"github.com/mynameistp/golang/lesson-04/my-project/bindings"
)

// ===== 在这里改：部署网络地址与私钥 =====

// RPC 地址：
//
//	本地 anvil   → http://127.0.0.1:8545
//	Sepolia 测试网 → https://sepolia.infura.io/v3/<Project ID>
//
// ⚠️ 真实 RPC 地址（含 Infura Project ID）属于凭据，不要写死在这里提交进仓库；
//
//	用环境变量传：export ETH_RPC_URL="https://sepolia.infura.io/v3/<Project ID>"
const defaultRPCURL = "http://127.0.0.1:8545"

// 部署者私钥（hex 字符串，可带 0x 前缀）。
// 这里放的是 anvil 的公开测试私钥，仅供本地链使用。
// ⚠️ 真实私钥用环境变量传：export SENDER_PRIVATE_KEY="0x<你的私钥>"
//
//	绝对不要把真实私钥写进本文件并提交进仓库。
const defaultPrivateKey = "0xac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80"

// ===== 改到这里为止 =====

/*
================================================================================
Counter 合约：部署与交互操作说明
================================================================================

【第 1 步】填配置

	改上面紧邻的两个常量：
		defaultRPCURL      RPC 地址
		                  本地 anvil → http://127.0.0.1:8545
		                  Sepolia   → https://sepolia.infura.io/v3/<Project ID>
		defaultPrivateKey  部署者私钥（hex，可带 0x）
		                  ⚠️ 真实网络私钥不要提交进仓库
	优先级：命令行 -rpc/-key  >  环境变量 ETH_RPC_URL/SENDER_PRIVATE_KEY  >  上面两个常量

【第 2 步】编译与运行

	cd /Users/newbit/work/repository/github/one/golang/lesson-04/my-project/bindings
	go run ./cmd/deploy                      # 直接跑
	go build -o /tmp/deploy ./cmd/deploy     # 或先编译成二进制再跑

	本地演练（先另开一个终端起链）：anvil
	再把 defaultRPCURL 设成 http://127.0.0.1:8545，私钥用 anvil 的公开测试私钥。

【第 3 步】命令行参数

	-rpc     <url>    RPC 地址，覆盖顶部常量
	-key     <hex>    私钥，覆盖顶部常量
	-attach  <0x..>   已有合约地址；给了就跳过部署，直接交互
	-init    <n>      部署时的初始计数值（默认 0）
	-max     <n>      部署时的计数值上限（默认 1000）
	-watch            持续监听 NumberIncremented 事件，不退出

	常用组合：
		go run ./cmd/deploy                                  部署 + 读 + 加一 + 拉历史事件
		go run ./cmd/deploy -attach 0x5FbDB2315678...aa3      连已有合约操作
		go run ./cmd/deploy -watch                           部署后守着事件流
		go run ./cmd/deploy -init 100 -max 5000              自定义初始值与上限部署

【第 4 步】可用的交互操作

	绑定对象 contract 是 *bindings.Counter，方法分三类：

	◆ 读（Call，不改链上状态、不花 gas）
		num, err := contract.Number(&bind.CallOpts{Context: ctx})      // 当前计数值
		max, err := contract.MaxNumber(&bind.CallOpts{Context: ctx})   // 计数值上限
		→ CallOpts 传 nil 也安全（bind 内部会 new 一个空的）

	◆ 写（Transact，要签名 + 扣 gas + 等上链）
		contract.Increment(opts)                          // 加一
		contract.IncrementBy(opts, big.NewInt(5))        // 加 5
		contract.Decrement(opts)                          // 减一
		contract.SetNumber(opts, big.NewInt(42))          // 直接设成 42
		contract.Reset(opts)                              // 归零

		写操作必须满足三条，缺一个就出错：
		  1) opts 不能是 nil —— bind 内部直接解引用 opts.GasPrice，nil 会 panic
		  2) opts.Signer 必须有 —— 否则报 "no signer to authorize the transaction with"
		  3) 发完要等 receipt —— bind.WaitMined 后检查 status，status != 1 就是 revert

		本脚本现成的写法（照抄即可）：
			writeOpts := &bind.TransactOpts{
				Context:   ctx,
				From:      auth.From,
				Signer:    auth.Signer,
				GasTipCap: auth.GasTipCap,
			}
			tx, err := contract.Increment(writeOpts)
			receipt, err := bind.WaitMined(ctx, client, tx)
			if receipt.Status != 1 { ... }   // status != 1 说明交易失败(revert)

	◆ 事件（合约里 4 个）
		NumberIncremented(newNumber, amount)   加法时触发，newNumber 带 indexed
		NumberDecremented(newNumber, amount)   减法时触发
		NumberSet(newNumber)                   直接设值时触发
		NumberReset()                          归零时触发

		两种拿法：
		// a) 拉历史：从部署区块开始往前翻
		it, err := contract.FilterNumberIncremented(&bind.FilterOpts{Start: startBlock}, nil)
		for it.Next() {
			ev := it.Event          // ev.NewNumber / ev.Amount / ev.Raw.TxHash
		}
		it.Close()

		// b) 实时订阅：chan 推过来
		sink := make(chan *bindings.CounterNumberIncremented, 32)
		sub, err := contract.WatchNumberIncremented(&bind.WatchOpts{Start: &startBlock}, sink, nil)
		for ev := range sink { ... }        // ev.NewNumber / ev.Amount

		注意：FilterOpts.Start 是 uint64（值），WatchOpts.Start 是 *uint64（指针），
		      两者类型不一样，写错编译不过。Start 一定要给部署区块，否则查不到历史事件。

【第 5 步】合约会 revert 的两种情况（会体现在交易失败里）

	CounterOverflow(current, max)  加到超过 maxNumber 上限
	CounterUnderflow()             number 已经是 0 还往下减
	另外 setNumber 设超过上限、incrementBy 传 0 也会 revert。

================================================================================
*/
func main() {
	var (
		rpcFlag = flag.String("rpc", "", "RPC 地址，覆盖文件顶部常量")
		keyFlag = flag.String("key", "", "私钥，覆盖文件顶部常量")
		attach  = flag.String("attach", "", "已有合约地址；给了就不部署，直接交互")
		initVal = flag.Int64("init", 0, "部署时的初始计数值")
		maxVal  = flag.Int64("max", 1000, "部署时的计数值上限")
		watch   = flag.Bool("watch", false, "部署/连接后持续监听 NumberIncremented 事件")
	)
	flag.Parse()

	ctx := context.Background()

	rpcURL := firstNonEmpty(*rpcFlag, os.Getenv("ETH_RPC_URL"), defaultRPCURL)
	keyHex := firstNonEmpty(*keyFlag, os.Getenv("SENDER_PRIVATE_KEY"), defaultPrivateKey)

	key, err := crypto.HexToECDSA(strings.TrimPrefix(keyHex, "0x"))
	if err != nil {
		log.Fatalf("私钥解析失败（%s）: %v", maskKey(keyHex), err)
	}

	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		log.Fatalf("连接 RPC 失败: %v", err)
	}
	defer client.Close()

	chainID, err := client.ChainID(ctx)
	if err != nil {
		log.Fatalf("读取 chainID 失败: %v", err)
	}
	fmt.Printf("已连接 %s  chainID=%s  部署者=%s\n", rpcURL, chainID, crypto.PubkeyToAddress(key.PublicKey).Hex())

	// auth 自带 From / Signer / Context，chainID 必须与节点一致，否则签名不合法
	auth, err := bind.NewKeyedTransactorWithChainID(key, chainID)
	if err != nil {
		log.Fatalf("创建签名器失败: %v", err)
	}
	auth.GasTipCap = big.NewInt(2_000_000_000) // 2 gwei，Sepolia 上必需

	// ---------- 0) 余额预检 ----------
	// 节点报 "gas required exceeds allowance (N)" 时，N = 余额 / gas 价格，
	// 说明这个数连一次状态变更交易的 gas 都买不起 —— 通常是账户没有测试币，
	// 或者私钥填错导致用了一个没钱的地址。这里提前查出来并说人话。
	balance, err := client.BalanceAt(ctx, auth.From, nil)
	if err != nil {
		log.Fatalf("查询余额失败: %v", err)
	}
	fmt.Printf("账户余额: %s ETH\n", weiToEth(balance))
	if balance.Sign() == 0 {
		log.Fatalf("部署者 %s 余额为 0，无法支付 gas。\n"+
			"  · 检查私钥是否填错（地址对不对：cast wallet address --private-key <你的私钥>）\n"+
			"  · 测试网需要先领币：Infura Dashboard → Faucets / cloud.google.com/ethereum/faucet",
			auth.From.Hex())
	}
	// 按当前 gas 价格算，这个余额够买多少 gas；不够一次普通交易就直接提示
	allowance := new(big.Int).Div(balance, auth.GasTipCap)
	if allowance.Cmp(big.NewInt(50_000)) < 0 {
		log.Fatalf("余额 %s ETH 按 %s gwei 的 gas 价格只够 %s gas，不足以发起交易。\n"+
			"  请先去 faucet 领测试币（建议至少 0.01 ETH）。",
			weiToEth(balance), new(big.Int).Div(auth.GasTipCap, big.NewInt(1e9)).String(), allowance.String())
	}

	// ---------- 1) 拿到合约实例 ----------
	var (
		contract   *bindings.Counter
		startBlock uint64
	)

	if *attach != "" {
		addr := common.HexToAddress(*attach)
		contract, err = bindings.NewCounter(addr, client)
		if err != nil {
			log.Fatalf("连接合约 %s 失败: %v", addr.Hex(), err)
		}
		startBlock = 0
		fmt.Printf("已连接已有合约 %s\n", addr.Hex())
	} else {
		addr, tx, c, err := bindings.DeployCounter(auth, client, big.NewInt(*initVal), big.NewInt(*maxVal))
		if err != nil {
			log.Fatalf("部署失败: %v", err)
		}
		fmt.Printf("部署交易已发出: %s\n", tx.Hash().Hex())

		receipt, err := bind.WaitMined(ctx, client, tx)
		if err != nil {
			log.Fatalf("等待部署确认失败: %v", err)
		}
		if receipt.Status != 1 {
			log.Fatalf("部署交易失败（receipt status=%d）", receipt.Status)
		}
		contract = c
		startBlock = receipt.BlockNumber.Uint64()
		fmt.Printf("合约地址: %s\n", addr.Hex())
		fmt.Printf("部署区块: %d   gasUsed: %d\n", receipt.BlockNumber, receipt.GasUsed)
	}

	// ---------- 2) 读 ----------
	callOpts := &bind.CallOpts{Context: ctx}

	num, err := contract.Number(callOpts)
	if err != nil {
		log.Fatalf("读取 number 失败: %v", err)
	}
	maxNum, err := contract.MaxNumber(callOpts)
	if err != nil {
		log.Fatalf("读取 maxNumber 失败: %v", err)
	}
	fmt.Printf("当前 number = %s   maxNumber = %s\n", num, maxNum)

	// ---------- 3) 写 ----------
	// 写操作的 opts 必须非 nil 且带 Signer（bind 内部会直接解引用 opts）
	writeOpts := &bind.TransactOpts{
		Context:   ctx,
		From:      auth.From,
		Signer:    auth.Signer,
		GasTipCap: auth.GasTipCap,
	}

	tx, err := contract.Increment(writeOpts)
	if err != nil {
		log.Fatalf("increment 失败: %v", err)
	}
	fmt.Printf("increment 交易已发出: %s\n", tx.Hash().Hex())

	receipt, err := bind.WaitMined(ctx, client, tx)
	if err != nil {
		log.Fatalf("等待交易确认失败: %v", err)
	}
	if receipt.Status != 1 {
		log.Fatalf("交易失败（receipt status=%d）", receipt.Status)
	}

	num, err = contract.Number(callOpts)
	if err != nil {
		log.Fatalf("读取 number 失败: %v", err)
	}
	fmt.Printf("increment 后 number = %s   gasUsed = %d\n", num, receipt.GasUsed)

	// ---------- 4) 历史事件 ----------
	printEvents(ctx, contract, startBlock)

	// ---------- 5) 持续监听 ----------
	if *watch {
		sink := make(chan *bindings.CounterNumberIncremented, 32)
		sub, err := contract.WatchNumberIncremented(&bind.WatchOpts{Start: &startBlock}, sink, nil)
		if err != nil {
			log.Fatalf("订阅事件失败: %v", err)
		}
		defer sub.Unsubscribe()

		fmt.Println("正在监听 NumberIncremented 事件，Ctrl+C 退出")
		for ev := range sink {
			fmt.Printf("[事件] newNumber=%s amount=%s block=%d tx=%s\n",
				ev.NewNumber, ev.Amount, ev.Raw.BlockNumber, ev.Raw.TxHash.Hex())
		}
	}
}

// printEvents 打印从 startBlock 起的 NumberIncremented 历史事件。
func printEvents(ctx context.Context, contract *bindings.Counter, startBlock uint64) {
	it, err := contract.FilterNumberIncremented(&bind.FilterOpts{Start: startBlock}, nil)
	if err != nil {
		log.Printf("过滤事件失败: %v", err)
		return
	}
	defer it.Close()

	count := 0
	for it.Next() {
		ev := it.Event
		fmt.Printf("[事件] newNumber=%s amount=%s block=%d tx=%s\n",
			ev.NewNumber, ev.Amount, ev.Raw.BlockNumber, ev.Raw.TxHash.Hex())
		count++
	}
	if err := it.Error(); err != nil {
		log.Printf("事件迭代出错: %v", err)
		return
	}
	fmt.Printf("共查到 %d 条 NumberIncremented 事件\n", count)
}

// firstNonEmpty 按顺序返回第一个非空字符串。
func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// maskKey 只回显私钥首尾各 4 位，避免整把私钥刷屏。
func maskKey(k string) string {
	if len(k) <= 12 {
		return "***"
	}
	return k[:6] + "..." + k[len(k)-4:]
}

// weiToEth 把 wei 转成可读的 ETH 字符串（不依赖外部库）。
func weiToEth(wei *big.Int) string {
	eth := new(big.Int).Div(wei, big.NewInt(1e18))
	frac := new(big.Int).Mod(wei, big.NewInt(1e18))
	return fmt.Sprintf("%s.%018s", eth.String(), frac.String())
}

// 保留 time 引用，便于后续加超时控制
var _ = time.Second
