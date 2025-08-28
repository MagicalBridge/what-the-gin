package main

import (
	"fmt"
	"log"

	"github.com/KyberNetwork/kyberswap-dex-lib/pkg/util/eth"
)

func main() {
	fmt.Println("测试 kyberswap-dex-lib 集成...")

	// 测试一个简单的功能
	// 这里使用了 kyberswap-dex-lib 的一个工具函数
	testAddr := "0x1234567890abcdef1234567890abcdef12345678"

	if eth.ValidateAddress(testAddr) {
		log.Printf("✅ 地址验证成功: %s 是有效的以太坊地址", testAddr)
	} else {
		log.Printf("❌ 地址验证失败: %s 不是有效的以太坊地址", testAddr)
	}

	fmt.Println("🎉 kyberswap-dex-lib 集成测试完成!")
}
