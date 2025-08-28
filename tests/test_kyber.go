package main

import (
	"fmt"
	"log"

	"github.com/KyberNetwork/kyberswap-dex-lib/pkg/util/eth"
	"github.com/ethereum/go-ethereum/common"
)

// testAddressValidation 测试以太坊地址验证功能
func testAddressValidation() {
	// 测试一个简单的功能
	// 这里使用了 kyberswap-dex-lib 的一个工具函数
	testAddr := "0x1234567890abcdef1234567890abcdef12345678"

	if eth.ValidateAddress(testAddr) {
		log.Printf("✅ 地址验证成功: %s 是有效的以太坊地址", testAddr)
	} else {
		log.Printf("❌ 地址验证失败: %s 不是有效的以太坊地址", testAddr)
	}
}

// testZeroAddress 测试零地址检查功能
func testZeroAddress() {
	// 测试零地址
	var zeroAddr common.Address
	if eth.IsZeroAddress(zeroAddr) {
		log.Printf("✅ 零地址检查成功: %s 是零地址", zeroAddr.Hex())
	} else {
		log.Printf("❌ 零地址检查失败: %s 不是零地址", zeroAddr.Hex())
	}

	// 测试非零地址
	nonZeroAddr := common.HexToAddress("0x1234567890abcdef1234567890abcdef12345678")
	if !eth.IsZeroAddress(nonZeroAddr) {
		log.Printf("✅ 非零地址检查成功: %s 不是零地址", nonZeroAddr.Hex())
	} else {
		log.Printf("❌ 非零地址检查失败: %s 是零地址", nonZeroAddr.Hex())
	}
}

func main() {
	fmt.Println("测试 kyberswap-dex-lib 集成...")

	// 调用地址验证测试
	testAddressValidation()

	// 调用零地址检查测试
	testZeroAddress()

	fmt.Println("🎉 kyberswap-dex-lib 集成测试完成!")
}
