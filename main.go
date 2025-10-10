package main

import (
	"fmt"
	"gin-web/utils"
	"log"

	"github.com/gin-gonic/gin"
)

func sayHello(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "hello",
	})
}

//func initDB(c *gin.Context) {
//	dsn := utils.GormDBConnection()
//	c.JSON(200, gin.H{
//		"message": dsn,
//	})
//}

func createArticle(c *gin.Context) {
	utils.Create()
	c.JSON(200, gin.H{
		"message": "写入数据成功",
	})
}

func retrieveArticle(c *gin.Context) {
	utils.Retrieve(1)
	c.JSON(200, gin.H{
		"message": "获取数据成功",
	})
}

func updateArticle(c *gin.Context) {
	utils.Update()
	c.JSON(200, gin.H{
		"message": "更新操作完成",
	})
}

func deleteArticle(c *gin.Context) {
	utils.Delete()
	c.JSON(200, gin.H{
		"message": "删除成功",
	})
}

func renderIndex(context *gin.Context) {
	context.HTML(200, "index.html", nil)
}

func renderUser(context *gin.Context) {
	context.HTML(200, "user/user.html", nil)
}

func verifyMerkle(c *gin.Context) {
	address := utils.VerifyMerkle()
	c.JSON(200, gin.H{
		"address": address,
	})
}

func getBalance(c *gin.Context) {
	address, balance, err := utils.GetBalance("0x2b754dEF498d4B6ADada538F01727Ddf67D91A7D")
	fmt.Println(err)
	c.JSON(200, gin.H{
		"address": address,
		"balance": balance,
	})
}

func generateMnemonic(c *gin.Context) {
	mnemonic, err := utils.GenerateMnemonic(256)
	fmt.Println(err)
	c.JSON(200, gin.H{
		"mnemonic": mnemonic,
	})
}

func generate_btc_legacy_address(c *gin.Context) {
	publicKey := "02ef67f85c8376cf609a494af8c3a043df98211dec573cf1b0eb17304439cab90d"
	legacy_address, err := utils.Generate_btc_legacy_address(publicKey)
	fmt.Println(err)
	c.JSON(200, gin.H{
		"legacy_address": legacy_address, // 1CzkhKbqwmDL4o8StBdttLNesLpDZpddmA
	})
}

func generate_btc_nested_sigwit_address(c *gin.Context) {
	publicKey := "03156348ed9b36ea17115fa9eb05b58151847b8c96ce1ce78bd000cd620a0ca73c"
	nested_sigwit_address, err := utils.GenerateNestedSigwitddress(publicKey)
	fmt.Println(err)
	c.JSON(200, gin.H{
		"nested_sigwit_address": nested_sigwit_address, // 38s6gqg48tCkuGPSBzAcYphMkRofxf5M5K
	})
}

func generate_btc_native_sigwit_address(c *gin.Context) {
	publicKey := "02944695f65c4d602054f3260a0926a19b1f2941ffec043faa8144f60ccdef4646"
	nested_sigwit_address, err := utils.GenerateNativeSegWitAddress(publicKey)
	fmt.Println(err)
	c.JSON(200, gin.H{
		"nested_sigwit_address": nested_sigwit_address, // bc1qgdqma0vzwa9ay49h7pcp87nu7velm5fjudhw0t
	})
}

// 单例模式调试接口
func debugSingleton(c *gin.Context) {
	// 第一次获取配置
	config1 := utils.GetConfig()
	config1Info := config1.GetInfo()

	// 修改配置
	config1.SetAppName("DydxProtocol")
	config1.SetDebugMode(true)
	modifiedInfo := config1.GetInfo()

	// 第二次获取配置 - 应该返回同一个实例
	config2 := utils.GetConfig()
	config2Info := config2.GetInfo()

	// 验证是否为同一个实例
	isSameInstance := config1 == config2

	c.JSON(200, gin.H{
		"message":          "单例模式调试结果",
		"first_get":        config1Info,
		"after_modify":     modifiedInfo,
		"second_get":       config2Info,
		"is_same_instance": isSameInstance,
		"config_details": gin.H{
			"app_name":     config1.AppName,
			"version":      config1.Version,
			"debug_mode":   config1.DebugMode,
			"database_url": config1.DatabaseURL,
		},
	})
}

func main() {
	r := gin.Default()

	// 加载模板文件
	r.LoadHTMLGlob("templates/**/*")

	// 设置全局静态文件目录
	r.Static("/assets", "./assets")
	//r.GET("/initDB", initDB)
	r.GET("/hello", sayHello)

	r.GET("/createArticle", createArticle)
	r.GET("/retrieveArticle", retrieveArticle)
	r.GET("/updateArticle", updateArticle)
	r.GET("/deleteArticle", deleteArticle)
	r.GET("/renderIndex", renderIndex)
	r.GET("/renderUser", renderUser)
	r.GET("/verifyMerkle", verifyMerkle)
	r.GET("/balance", getBalance)
	r.GET("/generateMnemonic", generateMnemonic)
	r.GET("/generate_btc_legacy_address", generate_btc_legacy_address)
	r.GET("/generate_btc_nested_sigwit_address", generate_btc_nested_sigwit_address)
	r.GET("/generate_btc_native_sigwit_address", generate_btc_native_sigwit_address)
	r.GET("/debugSingleton", debugSingleton)

	if err := r.Run(":9090"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
