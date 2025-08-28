package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/KyberNetwork/ethrpc"
	uniswapv1 "github.com/KyberNetwork/kyberswap-dex-lib/pkg/liquidity-source/uniswap/v1"
	"github.com/KyberNetwork/kyberswap-dex-lib/pkg/valueobject"
)

// testGetTotalExchangesSimple 简单测试 getTotalExchanges 方法
func testGetTotalExchangesSimple() {
	fmt.Println("🧪 开始简单测试 Uniswap V1 getTotalExchanges 方法...")

	// 创建以太坊主网的配置
	config := &uniswapv1.Config{
		ChainID:                  valueobject.ChainIDEthereum,                  // 以太坊主网
		MulticallContractAddress: "0x5BA1e12693Dc8F9c48aAD8770482f4739bEeD696", // 以太坊主网 multicall 合约
		FactoryAddress:           "0xc0a47dFe034B400B47bDaD5FecDa2621de6c4d95", // Uniswap V1 工厂合约地址
		NewPoolLimit:             10,                                           // 小批量测试
	}

	fmt.Printf("✅ 配置创建成功:\n")
	fmt.Printf("   - 链ID: %d\n", config.ChainID)
	fmt.Printf("   - 工厂地址: %s\n", config.FactoryAddress)
	fmt.Printf("   - 批量限制: %d\n", config.NewPoolLimit)

	// 创建 RPC 客户端 - 使用公共的以太坊 RPC 端点
	rpcEndpoint := "https://eth.llamarpc.com" // 免费的公共 RPC 端点
	rpcClient := ethrpc.New(rpcEndpoint)

	fmt.Printf("✅ RPC 客户端创建成功，端点: %s\n", rpcEndpoint)

	// 创建 PoolsListUpdater 实例
	updater := uniswapv1.NewPoolsListUpdater(config, rpcClient)
	fmt.Printf("✅ PoolsListUpdater 创建成功\n")

	// 创建上下文，设置合理的超时
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Println("\n📡 开始调用 GetNewPools 方法（这会间接调用 getTotalExchanges）...")

	// 通过 GetNewPools 间接测试 getTotalExchanges 方法
	startTime := time.Now()
	pools, metadata, err := updater.GetNewPools(ctx, nil)
	duration := time.Since(startTime)

	if err != nil {
		log.Printf("❌ GetNewPools 调用失败: %v", err)
		fmt.Println("\n💡 可能的原因:")
		fmt.Println("   - 网络连接问题")
		fmt.Println("   - RPC 端点限制")
		fmt.Println("   - Uniswap V1 合约地址不正确")
		return
	}

	fmt.Printf("✅ 成功调用 GetNewPools 方法！\n")
	fmt.Printf("   - 调用耗时: %v\n", duration)
	fmt.Printf("   - 获取到 %d 个池\n", len(pools))
	fmt.Printf("   - 元数据长度: %d 字节\n", len(metadata))

	if len(pools) > 0 {
		fmt.Printf("\n📋 第一个池的详细信息:\n")
		pool := pools[0]
		fmt.Printf("   - 池地址: %s\n", pool.Address)
		fmt.Printf("   - 交易所类型: %s\n", pool.Exchange)
		fmt.Printf("   - 池类型: %s\n", pool.Type)
		fmt.Printf("   - 代币数量: %d\n", len(pool.Tokens))

		if len(pool.Tokens) >= 2 {
			fmt.Printf("   - Token0 (ETH): %s\n", pool.Tokens[0].Address)
			fmt.Printf("   - Token1: %s\n", pool.Tokens[1].Address)
		}

		fmt.Printf("   - 交易费率: %f\n", pool.SwapFee)
		fmt.Printf("   - 创建时间戳: %d\n", pool.Timestamp)
	}

	// 尝试获取更多批次来了解总数
	fmt.Println("\n🔄 尝试获取第二批池来验证分页功能...")

	morePools, newMetadata, err := updater.GetNewPools(ctx, metadata)
	if err != nil {
		log.Printf("⚠️  第二批获取失败: %v", err)
	} else {
		fmt.Printf("✅ 第二批获取成功: %d 个池\n", len(morePools))
		fmt.Printf("   - 新元数据长度: %d 字节\n", len(newMetadata))
	}

	fmt.Printf("\n📊 测试总结:\n")
	fmt.Printf("   - getTotalExchanges 方法通过 GetNewPools 成功调用\n")
	fmt.Printf("   - 首批获取: %d 个池\n", len(pools))
	if err == nil {
		fmt.Printf("   - 次批获取: %d 个池\n", len(morePools))
		fmt.Printf("   - 总计获取: %d 个池\n", len(pools)+len(morePools))
	}
}

// testRPCConnection 测试 RPC 连接
func testRPCConnection() {
	fmt.Println("\n🔗 测试 RPC 连接...")

	endpoints := []string{
		"https://eth.llamarpc.com",
		"https://rpc.ankr.com/eth",
		"https://ethereum-rpc.publicnode.com",
	}

	for i, endpoint := range endpoints {
		fmt.Printf("   %d. 测试端点: %s\n", i+1, endpoint)

		rpcClient := ethrpc.New(endpoint)

		config := &uniswapv1.Config{
			ChainID:                  valueobject.ChainIDEthereum,
			MulticallContractAddress: "0x5BA1e12693Dc8F9c48aAD8770482f4739bEeD696",
			FactoryAddress:           "0xc0a47dFe034B400B47bDaD5FecDa2621de6c4d95",
			NewPoolLimit:             1, // 只获取1个池进行快速测试
		}

		updater := uniswapv1.NewPoolsListUpdater(config, rpcClient)

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

		_, _, err := updater.GetNewPools(ctx, nil)
		cancel()

		if err != nil {
			fmt.Printf("      ❌ 连接失败: %v\n", err)
		} else {
			fmt.Printf("      ✅ 连接成功\n")
			break // 找到可用的端点就停止
		}
	}
}

func main() {
	fmt.Println("🚀 Uniswap V1 getTotalExchanges 方法测试")
	fmt.Println("=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=")

	// 首先测试 RPC 连接
	testRPCConnection()

	fmt.Println("\n" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=")

	// 主要功能测试
	testGetTotalExchangesSimple()

	fmt.Println("\n" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=")
	fmt.Println("🎉 测试完成！")

	fmt.Println("\n💡 说明:")
	fmt.Println("   - getTotalExchanges 是 PoolsListUpdater 的私有方法")
	fmt.Println("   - 通过调用 GetNewPools 方法可以间接测试 getTotalExchanges")
	fmt.Println("   - GetNewPools 在内部会调用 getTotalExchanges 来获取总的交易所数量")
	fmt.Println("   - 然后基于这个总数来进行分批处理")
}
