# What The Gin - 区块链开发工具集

这是一个基于 Gin 框架的区块链开发工具集项目，集成了多种区块链相关的功能模块，包括 DEX 协议分析、钱包地址生成、Merkle 树验证等。

## 🚀 功能特性

### 核心功能
- **DEX 协议分析**: 支持 Uniswap V1 和 KyberSwap 协议的事件分析和交易处理
- **钱包地址生成**: 支持多种比特币地址格式生成
- **Merkle 树验证**: 提供 Merkle 树构建和验证功能
- **助记词生成**: 支持 BIP39 标准助记词生成
- **单例模式演示**: 包含完整的单例模式实现和调试接口

### 支持的区块链功能
- **比特币地址生成**:
  - Legacy 地址 (P2PKH)
  - Nested SegWit 地址 (P2SH-P2WPKH)
  - Native SegWit 地址 (P2WPKH)
- **以太坊集成**:
  - 余额查询
  - 交易分析
  - 智能合约事件处理

## 📋 系统要求

- Go 1.25.0 或更高版本
- MySQL 数据库 (用于 GORM 数据存储)
- 网络连接 (用于区块链 RPC 调用)

## 🛠️ 安装依赖

### 1. 克隆项目
```bash
git clone <repository-url>
cd what-the-gin
```

### 2. 安装 Go 依赖
```bash
go mod download
```

### 3. 配置数据库
确保 MySQL 服务正在运行，并根据需要修改数据库连接配置。

## 🚀 启动项目

### 1. 直接运行
```bash
go run main.go
```

### 2. 构建后运行
```bash
# 构建项目
go build -o what-the-gin main.go

# 运行可执行文件
./what-the-gin
```

### 3. 使用 go mod 运行
```bash
go run .
```

## 🌐 API 接口

项目启动后，服务器将在 `http://localhost:9090` 运行。

### 基础接口
- `GET /hello` - 基础问候接口
- `GET /renderIndex` - 渲染首页
- `GET /renderUser` - 渲染用户页面

### 数据库操作
- `GET /createArticle` - 创建文章
- `GET /retrieveArticle` - 获取文章
- `GET /updateArticle` - 更新文章
- `GET /deleteArticle` - 删除文章

### 区块链功能
- `GET /verifyMerkle` - Merkle 树验证
- `GET /balance` - 查询以太坊地址余额
- `GET /generateMnemonic` - 生成助记词

### 比特币地址生成
- `GET /generate_btc_legacy_address` - 生成 Legacy 地址
- `GET /generate_btc_nested_sigwit_address` - 生成 Nested SegWit 地址
- `GET /generate_btc_native_sigwit_address` - 生成 Native SegWit 地址

### 设计模式演示
- `GET /debugSingleton` - 单例模式调试接口

## 📁 项目结构

```
what-the-gin/
├── assets/                 # 静态资源文件
│   └── css/
├── config.yml             # 配置文件
├── contract_event_analyze/ # 合约事件分析模块
├── docs/                  # 项目文档
├── singleton_demo/         # 单例模式演示
├── templates/             # HTML 模板文件
├── tests/                 # 测试文件
│   └── uniswapV1/        # Uniswap V1 测试
├── utils/                 # 工具函数
│   ├── singleton.go      # 单例模式实现
│   ├── getBalance.go     # 余额查询
│   ├── generate_*.go     # 地址生成工具
│   └── ...
├── main.go               # 主程序入口
├── go.mod               # Go 模块文件
└── go.sum               # 依赖校验文件
```

## 🔧 配置说明

### 数据库配置
项目使用 GORM 进行数据库操作，支持 MySQL 数据库。

### 网络配置
在 `config.yml` 中配置区块链网络连接参数：
- RPC 节点地址
- API 密钥
- 超时设置
- 确认数设置

## 🧪 测试

### 运行测试
```bash
# 运行所有测试
go test ./...

# 运行特定测试
go test ./tests/
```

### 单例模式测试
访问 `http://localhost:9090/debugSingleton` 来测试单例模式的实现。

## 📚 文档

项目包含详细的文档说明：
- `docs/go模块系统中replace和require的区别.md`
- `docs/kyberswap-dex-lib包架构设计.md`
- `docs/一个具体的场景来分析整个流程.md`
- `docs/解析和梳理uniswapv1中.md`

## 🤝 贡献

欢迎提交 Issue 和 Pull Request 来改进这个项目。

## 📄 许可证

本项目采用 MIT 许可证。

## 🔗 相关链接

- [Gin 框架文档](https://gin-gonic.com/)
- [GORM 文档](https://gorm.io/)
- [以太坊 Go 客户端](https://github.com/ethereum/go-ethereum)
- [KyberSwap DEX 库](https://github.com/KyberNetwork/kyberswap-dex-lib)
