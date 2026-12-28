package main

import (
	"context"
	"crypto/ecdsa"
	"flag"
	"fmt"
	"log"
	"math/big"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

// ETH sepolia 测试网：https://sepolia.infura.io/v3/3b94dad5349749a1b54ff9420c179af6
// infura secret: jxMf/ZiPxaL8fndCi5GlMBZy0emLa6XAwTNp8Pk8fPFCBuIuZEVnOg
// go run main --op query --number <区块>

// go run main --op transfer to-- <转账地址> --amount <金额>

func main() {
	blockNumberFlag := flag.Uint64("number", 0, "block number to query")
	var optionType string
	var toAddress string
	var amountStr string
	flag.StringVar(&optionType, "op", "", "type include query | transfer")
	flag.StringVar(&toAddress, "to", "", "trandfer to address")
	flag.StringVar(&amountStr, "amount", "", "transfer to amount, e.g. 0.01")
	// rateLimiteFlag := flag.Int("rate-limit", 200, "rate limit in milliseconds between requests")

	flag.Parse()

	rpcUrl := os.Getenv("ETH_RPC_URL")
	if rpcUrl == "" {
		rpcUrl = "https://sepolia.infurao/v3/3b94dad5349749a1b54ff9420c179af6"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// coneection sepolia
	conn, err := ethclient.DialContext(ctx, rpcUrl)
	if err != nil {
		log.Fatalf("failed to connect to Ethereum node: %v", err)
	}
	defer conn.Close()

	switch optionType {
	case "query", "Query":
		if *blockNumberFlag == 0 {
			log.Fatal("block number is required for query option, e.g. -number 12345")
		}
		num := new(big.Int).SetUint64(*blockNumberFlag)
		block, err := fetchBlockWithRetry(ctx, conn, num, 3)
		if err != nil {
			log.Fatalf("failed to fetch block %s: %v", num, err)
		}
		// 查询指定区块号信息（包含：区块hash、时间戳、交易数量等）
		printBlockInfo("Block:"+num.String(), block)
		return
	case "transfer", "Transfer":
		if !common.IsHexAddress(toAddress) {
			log.Fatalf("invalid --to address %q", toAddress)
		}
		amount, err := parseEthAmount(amountStr)
		if err != nil {
			log.Fatalf("invalid --amount: %v", err)
		}
		if amount.Sign() <= 0 {
			log.Fatalf("transfer mode requires --to and --amount flags")
		}
		sendTransfer(rpcUrl, toAddress, amount)
		return
	default:
		log.Fatalf("unknown option %q, want one of: query | transfer", optionType)
	}
}

// parseEthAmount 把十进制 ETH 金额精确转换成 wei（1 ETH = 1e18 wei）。
// 用 big.Rat 解析而不是 float64，避免十进制小数转 wei 时丢精度
// （例如 0.29 ETH 用 float64 会算成 289999999999999980 wei）。
func parseEthAmount(s string) (*big.Int, error) {
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		return nil, fmt.Errorf("invalid decimal amount %q", s)
	}
	r.Mul(r, new(big.Rat).SetInt64(1e18))
	return new(big.Int).Quo(r.Num(), r.Denom()), nil
}

func sendTransfer(rpcURL, toAddress string, valueWei *big.Int) {
	privKeyHex := os.Getenv("SENDER_PRIVATE_KEY")
	if privKeyHex == "" {
		log.Fatal("SENDER_PRIVATE_KEY is not set (required for send mode)")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := ethclient.DialContext(ctx, rpcURL)
	if err != nil {
		log.Fatalf("failed to connect ethereum node: %v", err)
	}
	defer client.Close()

	//解析私钥
	privKey, err := crypto.HexToECDSA(privKeyHex)
	if err != nil {
		log.Fatalf("failed to parse privateKey: %v", err)
	}

	publicKey := privKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatalf("error casting public key to ECDSA")
	}

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	toAddr := common.HexToAddress(toAddress)

	// 发送前检查收款方是不是合约：普通 EOA 的 code 是 "0x"。
	// 合约（尤其是 EIP-7702 委托账户）收到普通 ETH 转账时可能 revert，
	// 表现为交易 status=0、gas 全烧、金额原路退回。
	code, err := client.CodeAt(ctx, toAddr, nil)
	if err != nil {
		log.Fatalf("failed to get code of %s: %v", toAddr.Hex(), err)
	}
	if len(code) > 0 {
		if len(code) == 23 && common.Bytes2Hex(code[:3]) == "ef0100" {
			log.Printf("[Warn] 收款方 %s 是 EIP-7702 委托账户（委托目标 0x%s），", toAddr.Hex(), common.Bytes2Hex(code[3:]))
			log.Printf("[Warn] 普通 ETH 转账会执行目标合约的逻辑，很可能被 revert（交易失败、gas 被扣、金额退回）。")
			log.Printf("[Warn] 建议改用普通 EOA 地址收款，或先用小额（如 0.0001 ETH）试一次。")
		} else {
			log.Printf("[Warn] 收款方 %s 是合约（code %d 字节），普通 ETH 转账可能被 revert。", toAddr.Hex(), len(code))
			log.Printf("[Warn] 建议先用小额（如 0.0001 ETH）试一次，确认成功再转大额。")
		}
	}

	// 获取链ID
	chain, err := client.ChainID(ctx)
	if err != nil {
		log.Fatalf("failed to get chain Id: %v", chain)
	}

	// 获取nonce
	nonce, err := client.PendingNonceAt(ctx, fromAddress)
	if err != nil {
		log.Fatalf("failed to get nonce: %v", nonce)
	}

	// 获取Gas价格（使用EIP-1559动态费用）
	gasTipCap, err := client.SuggestGasTipCap(ctx)
	if err != nil {
		log.Fatalf("failed to get tip cap: %v", err)
	}

	// Sepolia 上 SuggestGasTipCap 有时会返回接近 0 的值（例如 2 wei），
	// 优先级过低会导致交易长时间卡在 mempool 里，这里给一个 1 gwei 的下限。
	const minTipCapWei = 1_000_000_000
	if gasTipCap.Cmp(big.NewInt(minTipCapWei)) < 0 {
		gasTipCap = big.NewInt(minTipCapWei)
	}

	//获取最新区块的base gas free
	header, err := client.HeaderByNumber(ctx, nil)
	if err != nil {
		log.Fatalf("failed to get header: %v", err)
	}

	baseFee := header.BaseFee
	if baseFee == nil {
		// 如果不支持EIP-1559,使用传统 gas price
		gasPrice, err := client.SuggestGasPrice(ctx)
		if err != nil {
			log.Fatalf("failed to get gas price: %v", err)
		}
		baseFee = gasPrice
	}

	// fee cap = base fee * 2 + tip cap（简单策略）
	gasFeeCap := new(big.Int).Add(
		new(big.Int).Mul(baseFee, big.NewInt(2)),
		gasTipCap,
	)

	// gasLimit 估算：不能用写死的 21000（那只是普通转账的内置 gas）。
	//  - 收款方是「全新账户」（还不存在）时，Sepolia 的新规则要额外付
	//    AccountCreationSize(120) * CostPerStateByte(1530) = 183,600 的 state gas，
	//    总共约 204,600，只给 21000 会 out of gas → 交易 revert。
	//  - 收款方是 EIP-7702 委托账户时，委托处理也要额外 gas（约 24,393）。
	// 所以这里用 EstimateGas 估算，并留 20% 余量。
	gasLimit, err := client.EstimateGas(ctx, ethereum.CallMsg{
		From:  fromAddress,
		To:    &toAddr,
		Value: valueWei,
	})
	if err != nil {
		log.Fatalf("failed to estimate gas: %v", err)
	}
	gasLimit = gasLimit + gasLimit/5
	log.Printf("Estimated Gas Limit  : %d (纯转账 21000 + 状态/委托开销)", gasLimit)

	// 检查余额是否足够
	balance, err := client.BalanceAt(ctx, fromAddress, nil)
	if err != nil {
		log.Fatalf("failed to get balance: %v", balance)
	}

	//计算总费用
	totalCost := new(big.Int).Add(
		valueWei,
		new(big.Int).Mul(gasFeeCap, big.NewInt(int64(gasLimit))),
	)

	if balance.Cmp(totalCost) < 0 {
		log.Fatalf("insufficient balance: have %s wei, need %s wei ", balance.String(), totalCost.String())
	}

	// 构造交易
	txData := &types.DynamicFeeTx{
		ChainID:   chain,
		Nonce:     nonce,
		GasTipCap: gasTipCap,
		GasFeeCap: gasFeeCap,
		Gas:       gasLimit,
		To:        &toAddr,
		Value:     valueWei,
		Data:      nil,
	}
	tx := types.NewTx(txData)

	// 签名交易
	signer := types.NewLondonSigner(chain)
	signedTx, err := types.SignTx(tx, signer, privKey)
	if err != nil {
		log.Fatalf("failed to sign transation: %v", err)
	}

	// 发送交易
	if err := client.SendTransaction(ctx, signedTx); err != nil {
		log.Fatalf("failed to send transaction: %v", err)
	}

	//输出交易信息
	txHash := signedTx.Hash()
	fmt.Println("===== Transaction Send =====")
	fmt.Printf("From                 : %s\n", fromAddress.Hex())
	fmt.Printf("To                   : %s\n", toAddr.Hex())
	fmt.Printf("Value                : %s ETH (%s Wei)\n", weiToEth(valueWei), valueWei.String())
	fmt.Printf("Gas Limit            : %d\n", gasLimit)
	fmt.Printf("Gas Tip Cap          : %s Wei\n", gasTipCap.String())
	fmt.Printf("Gas Fee Cap          : %s Wei\n", gasFeeCap.String())
	fmt.Printf("Nonce                : %d\n", nonce)
	fmt.Printf("Tx Hash              : %s\n", txHash.Hex())
	fmt.Println("  等待交易被打包进区块（receipt 里才有区块号和执行状态）...")

	// 等待上链：交易广播后先在 mempool 里 pending，被打包进区块才有 receipt。
	// receipt 里才有区块号（BlockNumber）和执行结果（Status）。
	receipt := waitForReceipt(client, txHash, 3*time.Minute)
	if receipt == nil {
		log.Printf("[Warn] 交易 %s 在 3 分钟内仍未上链，可能还在 mempool 里 pending。", txHash.Hex())
		fmt.Printf(" 查询状态：https://sepolia.etherscan.io/tx/%s\n", txHash.Hex())
		return
	}

	fmt.Printf("Block Number         : %d\n", receipt.BlockNumber)
	fmt.Printf("Block Hash           : %s\n", receipt.BlockHash.Hex())
	fmt.Printf("Gas Used             : %d\n", receipt.GasUsed)
	fmt.Printf("Effective Gas Price  : %s Wei\n", receipt.EffectiveGasPrice.String())
	if receipt.Status == types.ReceiptStatusSuccessful {
		fmt.Printf("Status               : %d (success)\n", receipt.Status)
		fmt.Printf(" 转账成功，%s ETH 已到账 %s\n", weiToEth(valueWei), toAddr.Hex())
	} else {
		fee := new(big.Int).Mul(receipt.EffectiveGasPrice, big.NewInt(int64(receipt.GasUsed)))
		fmt.Printf("Status               : %d (failed / reverted)\n", receipt.Status)
		fmt.Printf(" 交易已上链但执行失败(revert)：gas %d 已从发送方扣除（%s Wei），", receipt.GasUsed, fee.String())
		fmt.Printf("转账金额 %s ETH 已原路退回发送方 %s\n", weiToEth(valueWei), fromAddress.Hex())
		fmt.Printf(" 常见原因：收款方是合约且不接受普通 ETH 转账（如 EIP-7702 委托账户）。\n")
	}
	fmt.Printf(" 浏览器查看：https://sepolia.etherscan.io/tx/%s\n", txHash.Hex())
}

// waitForReceipt 轮询等待交易被打包，拿到 receipt（区块号 + 执行状态）。
// 返回 nil 表示在超时时间内没有等到。
func waitForReceipt(client *ethclient.Client, txHash common.Hash, timeout time.Duration) *types.Receipt {
	deadline := time.Now().Add(timeout)
	for {
		receipt, err := client.TransactionReceipt(context.Background(), txHash)
		if err == nil {
			return receipt
		}
		// ethclient 在交易还没被打包时返回 "not found"
		if !strings.Contains(err.Error(), "not found") {
			log.Printf("[Wait] 查询 receipt 出错: %v", err)
		}
		if time.Now().After(deadline) {
			return nil
		}
		time.Sleep(3 * time.Second)
	}
}

// weiToEth 把 wei 转成 ETH 的十进制字符串，仅用于展示
func weiToEth(wei *big.Int) string {
	f, _ := new(big.Float).SetPrec(64).Quo(
		new(big.Float).SetPrec(64).SetInt(wei),
		big.NewFloat(1e18),
	).Float64()
	return strconv.FormatFloat(f, 'f', 6, 64)
}

func printBlockInfo(title string, block *types.Block) {
	fmt.Println("==============================================")
	fmt.Println(title)
	fmt.Println("==============================================")
	fmt.Printf("Block: %+v\n", block)

	//基本信息
	fmt.Printf("Number           : %d\n", block.Number())
	fmt.Printf("Hash           : %s\n", block.Hash().Hex())
	fmt.Printf("Parent Hash           : %s\n", block.ParentHash().Hex())

	//时间信息
	blockTime := time.Unix(int64(block.Time()), 0)
	fmt.Printf("Time           : %s\n", blockTime.Format(time.RFC3339))
	fmt.Printf("Time (Local)           : %s\n", blockTime.Local().Format("2006-01-02 15:04:05 MST"))

	//Gas信息
	gasUsed := block.GasUsed()
	gasLimit := block.GasLimit()
	gasUsagePercent := float64(gasUsed) / float64(gasLimit) * 100
	fmt.Printf("Gas Used           : %d(%.2f)\n", gasUsed, gasUsagePercent)
	fmt.Printf("Gas Limit           : %d\n", gasLimit)

	// 交易信息
	txCount := len(block.Transactions())
	fmt.Printf("Tx Count           : %d\n", txCount)

	//区块根信息
	fmt.Printf("State Root   : %s\n", block.Root().Hex())
	fmt.Printf("Tx Root      : %s\n", block.TxHash().Hex())
	fmt.Printf("Receipt Root : %s\n", block.ReceiptHash().Hex())

	//区块奖励相关信息
	conbase := block.Coinbase()
	if conbase != (common.Address{}) {
		fmt.Printf("Conibase       : %v\n", conbase)
	}
	fmt.Println("==============================================")
}

// 带重试的区块查询
func fetchBlockWithRetry(ctx context.Context, conn *ethclient.Client, blockNum *big.Int, maxRetries int) (*types.Block, error) {
	var lastErr error

	for i := range maxRetries {
		reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		block, err := conn.BlockByNumber(reqCtx, blockNum)
		cancel()

		if err == nil {
			return block, nil
		}
		lastErr = err
		if i < maxRetries-1 {
			backoff := time.Duration(i+1) * 500 * time.Millisecond
			log.Printf("[Warn] failed to detch block %s, retry %d/%d after %v: %v", blockNum.String(), i+1, maxRetries, backoff, err)
			time.Sleep(backoff)
		}
	}

	return nil, fmt.Errorf("failed after %d retries: %w", maxRetries, lastErr)
}
