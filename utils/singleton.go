package utils

import (
	"fmt"
	"sync"
)

// Config 是配置结构体，演示单例模式的核心结构
type Config struct {
	AppName     string
	Version     string
	DebugMode   bool
	DatabaseURL string
}

// 全局单例变量
var (
	configInstance *Config
	once           sync.Once
)

// NewConfig 创建新的配置实例
func NewConfig() *Config {
	return &Config{
		AppName:     "MyApp",
		Version:     "1.0.0",
		DebugMode:   false,
		DatabaseURL: "localhost:5432",
	}
}

// GetConfig 获取配置单例实例
// 这是单例模式的核心方法，使用 sync.Once 确保只初始化一次
func GetConfig() *Config {
	once.Do(func() {
		configInstance = NewConfig()
		fmt.Println("配置实例已创建")
	})
	return configInstance
}

// SetAppName 设置应用名称
func (c *Config) SetAppName(name string) {
	c.AppName = name
}

// SetDebugMode 设置调试模式
func (c *Config) SetDebugMode(debug bool) {
	c.DebugMode = debug
}

// GetInfo 获取配置信息
func (c *Config) GetInfo() string {
	return fmt.Sprintf("应用: %s, 版本: %s, 调试模式: %t",
		c.AppName, c.Version, c.DebugMode)
}
