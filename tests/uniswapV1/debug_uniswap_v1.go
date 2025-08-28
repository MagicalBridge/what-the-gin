package main

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	fmt.Println("🔍 调试 Uniswap V1 合约调用问题")
	fmt.Println("==================================================")

	// 使用你的 Alchemy 端点
	rpcEndpoint := "https://eth-mainnet.g.alc6P33G7-egTs8"
	client, err := ethclient.Dial(rpcEndpoint)

	if err != nil {
		fmt.Printf("❌ 连接 RPC 失败: %v\n", err)
		return
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 测试1: 检查 Uniswap V1 工厂合约是否存在
	fmt.Println("📋 测试1: 检查 Uniswap V1 工厂合约")
	factoryAddress := common.HexToAddress("0xc0a47dFe034B400B47bDaD5FecDa2621de6c4d95")

	// 获取合约代码
	code, err := client.CodeAt(ctx, factoryAddress, nil)
	if err != nil {
		fmt.Printf("❌ 获取合约代码失败: %v\n", err)
		return
	}

	if len(code) == 0 {
		fmt.Printf("❌ 合约不存在或没有代码: %s\n", factoryAddress.Hex())
		return
	}

	fmt.Printf("✅ 工厂合约存在，代码长度: %d 字节\n", len(code))

	// 测试2: 直接调用 tokenCount 方法
	fmt.Println("\n📋 测试2: 直接调用 tokenCount 方法")

	// tokenCount() 方法的函数签名: 0x9f181b5e
	callData := common.FromHex("0x9f181b5e")

	result, err := client.CallContract(ctx, ethereum.CallMsg{
		To:   &factoryAddress,
		Data: callData,
	}, nil)

	if err != nil {
		fmt.Printf("❌ 调用 tokenCount 失败: %v\n", err)
		return
	}

	if len(result) == 0 {
		fmt.Printf("❌ tokenCount 返回空结果\n")
		return
	}

	fmt.Printf("✅ tokenCount 调用成功，原始结果: %x\n", result)

	// 解析结果
	if len(result) >= 32 { // 32 bytes for uint256
		tokenCount := new(big.Int).SetBytes(result)
		fmt.Printf("✅ 解析后的代币总数: %s\n", tokenCount.String())
	}

	// 测试3: 检查 Multicall 合约
	fmt.Println("\n📋 测试3: 检查 Multicall 合约")
	multicallAddress := common.HexToAddress("0x5BA1e12693Dc8F9c48aAD8770482f4739bEeD696")

	multicallCode, err := client.CodeAt(ctx, multicallAddress, nil)
	if err != nil {
		fmt.Printf("❌ 获取 Multicall 合约代码失败: %v\n", err)
	} else if len(multicallCode) == 0 {
		fmt.Printf("❌ Multicall 合约不存在: %s\n", multicallAddress.Hex())
	} else {
		fmt.Printf("✅ Multicall 合约存在，代码长度: %d 字节\n", len(multicallCode))
	}

	// 测试4: 尝试另一个 Multicall 地址
	fmt.Println("\n📋 测试4: 尝试另一个 Multicall 地址")
	multicallAddress2 := common.HexToAddress("0xeefBa1e63905eF1D7ACbA5a8513c70307C1cE441")

	multicallCode2, err := client.CodeAt(ctx, multicallAddress2, nil)
	if err != nil {
		fmt.Printf("❌ 获取 Multicall2 合约代码失败: %v\n", err)
	} else if len(multicallCode2) == 0 {
		fmt.Printf("❌ Multicall2 合约不存在: %s\n", multicallAddress2.Hex())
	} else {
		fmt.Printf("✅ Multicall2 合约存在，代码长度: %d 字节\n", len(multicallCode2))
	}

	fmt.Println("\n==================================================")
	fmt.Println("🎯 调试总结:")
	fmt.Println("   - 如果工厂合约存在且 tokenCount 调用成功，问题可能在 Multicall")
	fmt.Println("   - 如果 tokenCount 返回空结果，可能是合约已废弃或方法签名错误")
	fmt.Println("   - 建议使用直接合约调用而不是 Multicall")
}
