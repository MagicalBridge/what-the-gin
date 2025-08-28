package main

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/KyberNetwork/ethrpc"
	uniswapv1 "github.com/KyberNetwork/kyberswap-dex-lib/pkg/liquidity-source/uniswap/v1"
	"github.com/KyberNetwork/kyberswap-dex-lib/pkg/valueobject"
)

// testGetTotalExchanges 测试 getTotalExchanges 方法
func testGetTotalExchanges() {
	fmt.Println("🧪 开始测试 Uniswap V1 getTotalExchanges 方法...")

	// 创建以太坊主网的配置
	config := &uniswapv1.Config{
		ChainID:                  valueobject.ChainIDEthereum,                  // 以太坊主网
		MulticallContractAddress: "0x5BA1e12693Dc8F9c48aAD8770482f4739bEeD696", // 以太坊主网 multicall 合约
		FactoryAddress:           "0xc0a47dFe034B400B47bDaD5FecDa2621de6c4d95", // Uniswap V1 工厂合约地址
		NewPoolLimit:             100,                                          // 每次获取100个池
	}

	// 创建 RPC 客户端
	// 这里使用 Infura 的免费端点，你也可以替换为其他 RPC 提供商
	rpcEndpoint := "https://mainnet.infura.io/v3/9aa3d95b3bc440fa88ea12eaa4456161" // 示例 Infura 端点
	rpcClient := ethrpc.New(rpcEndpoint)

	// 创建 PoolsListUpdater 实例
	updater := uniswapv1.NewPoolsListUpdater(config, rpcClient)

	// 创建上下文，设置超时
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 测试 getTotalExchanges 方法
	fmt.Println("📡 正在调用 getTotalExchanges 方法...")

	// 由于 getTotalExchanges 是私有方法，我们需要通过 GetNewPools 来间接测试
	// 或者我们可以创建一个包装器来访问这个方法

	// 方法1: 通过 GetNewPools 间接测试
	fmt.Println("🔄 通过 GetNewPools 方法间接测试...")

	// 第一次调用，获取第一批池
	pools, metadata, err := updater.GetNewPools(ctx, nil)
	if err != nil {
		log.Printf("❌ GetNewPools 调用失败: %v", err)
		return
	}

	fmt.Printf("✅ 成功获取池信息:\n")
	fmt.Printf("   - 获取到 %d 个池\n", len(pools))
	fmt.Printf("   - 元数据长度: %d 字节\n", len(metadata))

	if len(pools) > 0 {
		// 显示第一个池的详细信息
		pool := pools[0]
		fmt.Printf("   - 第一个池信息:\n")
		fmt.Printf("     * 地址: %s\n", pool.Address)
		fmt.Printf("     * 交易所类型: %s\n", pool.Exchange)
		fmt.Printf("     * 池类型: %s\n", pool.Type)
		fmt.Printf("     * 代币数量: %d\n", len(pool.Tokens))
		if len(pool.Tokens) >= 2 {
			fmt.Printf("     * Token0: %s\n", pool.Tokens[0].Address)
			fmt.Printf("     * Token1: %s\n", pool.Tokens[1].Address)
		}
		fmt.Printf("     * 交易费率: %f\n", pool.SwapFee)
		fmt.Printf("     * 时间戳: %d\n", pool.Timestamp)
	}

	// 方法2: 创建一个测试用的包装器来直接测试 getTotalExchanges
	fmt.Println("\n🧮 尝试估算总交易所数量...")

	// 通过多次调用 GetNewPools 来估算总数量
	totalPools := 0
	currentMetadata := metadata
	maxIterations := 5 // 限制迭代次数避免无限循环

	for i := 0; i < maxIterations; i++ {
		morePools, newMetadata, err := updater.GetNewPools(ctx, currentMetadata)
		if err != nil {
			log.Printf("⚠️  第 %d 次迭代失败: %v", i+1, err)
			break
		}

		if len(morePools) == 0 {
			fmt.Printf("✅ 已获取完所有池，总数估算: %d\n", totalPools)
			break
		}

		totalPools += len(morePools)
		currentMetadata = newMetadata

		fmt.Printf("   - 第 %d 次迭代: 获取 %d 个池，累计 %d 个\n", i+1, len(morePools), totalPools)

		// 为了避免请求过于频繁，添加小延迟
		time.Sleep(1 * time.Second)
	}

	fmt.Printf("📊 测试总结:\n")
	fmt.Printf("   - 初始批次获取: %d 个池\n", len(pools))
	fmt.Printf("   - 估算总池数量: %d 个\n", totalPools)
}

// testUniswapV1Integration 测试 Uniswap V1 集成功能
func testUniswapV1Integration() {
	fmt.Println("🔗 测试 Uniswap V1 集成功能...")

	// 测试配置创建
	config := &uniswapv1.Config{
		ChainID:                  valueobject.ChainIDEthereum,
		MulticallContractAddress: "0x5BA1e12693Dc8F9c48aAD8770482f4739bEeD696",
		FactoryAddress:           "0xc0a47dFe034B400B47bDaD5FecDa2621de6c4d95",
		NewPoolLimit:             10, // 小批量测试
	}

	fmt.Printf("✅ 配置创建成功:\n")
	fmt.Printf("   - 链ID: %d\n", config.ChainID)
	fmt.Printf("   - 工厂地址: %s\n", config.FactoryAddress)
	fmt.Printf("   - 批量限制: %d\n", config.NewPoolLimit)

	// 测试 RPC 客户端创建
	rpcClient := ethrpc.New("https://mainnet.infura.io/v3/9aa3d95b3bc440fa88ea12eaa4456161")
	fmt.Printf("✅ RPC 客户端创建成功\n")

	// 测试 PoolsListUpdater 创建
	updater := uniswapv1.NewPoolsListUpdater(config, rpcClient)
	fmt.Printf("✅ PoolsListUpdater 创建成功\n")

	// 简单的连接测试
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	fmt.Println("🔍 进行简单的连接测试...")

	// 尝试获取一小批池来验证连接
	pools, _, err := updater.GetNewPools(ctx, nil)
	if err != nil {
		log.Printf("❌ 连接测试失败: %v", err)
		fmt.Println("💡 提示: 请检查网络连接和 RPC 端点是否正常")
		return
	}

	if len(pools) > 0 {
		fmt.Printf("✅ 连接测试成功，获取到 %d 个池\n", len(pools))
	} else {
		fmt.Printf("⚠️  连接成功但未获取到池信息\n")
	}
}

// testErrorHandling 测试错误处理
func testErrorHandling() {
	fmt.Println("🚨 测试错误处理...")

	// 测试无效的 RPC 端点
	fmt.Println("   测试无效 RPC 端点...")
	config := &uniswapv1.Config{
		ChainID:                  valueobject.ChainIDEthereum,
		MulticallContractAddress: "0x5BA1e12693Dc8F9c48aAD8770482f4739bEeD696",
		FactoryAddress:           "0xc0a47dFe034B400B47bDaD5FecDa2621de6c4d95",
		NewPoolLimit:             10,
	}

	// 使用无效的 RPC 端点
	invalidRpcClient := ethrpc.New("https://invalid-endpoint.com")
	updater := uniswapv1.NewPoolsListUpdater(config, invalidRpcClient)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, _, err := updater.GetNewPools(ctx, nil)
	if err != nil {
		fmt.Printf("✅ 错误处理正常: %v\n", err)
	} else {
		fmt.Printf("⚠️  预期应该出现错误，但调用成功了\n")
	}

	// 测试超时处理
	fmt.Println("   测试超时处理...")
	validRpcClient := ethrpc.New("https://mainnet.infura.io/v3/9aa3d95b3bc440fa88ea12eaa4456161")
	validUpdater := uniswapv1.NewPoolsListUpdater(config, validRpcClient)

	// 设置非常短的超时
	shortCtx, shortCancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
	defer shortCancel()

	_, _, err = validUpdater.GetNewPools(shortCtx, nil)
	if err != nil {
		fmt.Printf("✅ 超时处理正常: %v\n", err)
	} else {
		fmt.Printf("⚠️  预期应该超时，但调用成功了\n")
	}
}

func main() {
	fmt.Println("🚀 开始 Uniswap V1 getTotalExchanges 方法测试")
	fmt.Println(strings.Repeat("=", 60))

	// 基础集成测试
	testUniswapV1Integration()

	fmt.Println("\n" + strings.Repeat("=", 60))

	// 主要功能测试
	testGetTotalExchanges()

	fmt.Println("\n" + strings.Repeat("=", 60))

	// 错误处理测试
	testErrorHandling()

	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("🎉 所有测试完成!")
}
