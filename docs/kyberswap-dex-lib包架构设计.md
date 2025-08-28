## 项目概述

`kyberswap-dex-lib` 是 KyberSwap 去中心化交易所聚合器的核心库，主要用于：
1. **获取流动性池信息**
2. **跟踪最新池状态**  
3. **模拟交换输出**
4. **寻找最优聚合路由**

## 核心架构设计

### 1. 三层接口架构

项目采用了清晰的三层接口设计，每个流动性源都需要实现：

```go
// 池列表更新器 - 增量获取新池
type IPoolsListUpdater interface {
    GetNewPools(ctx context.Context, metadataBytes []byte) ([]entity.Pool, []byte, error)
}

// 池状态跟踪器 - 根据链上事件更新池状态
type IPoolTracker interface {
    GetNewPoolState(ctx context.Context, p entity.Pool, params GetNewPoolStateParams) (entity.Pool, error)
}

// 池模拟器 - 模拟交换计算输出
type IPoolSimulator interface {
    CalcAmountOut(params CalcAmountOutParams) (*CalcAmountOutResult, error)
    CloneState() IPoolSimulator
    UpdateBalance(params UpdateBalanceParams)
    // ... 其他方法
}
```

### 2. 插件化流动性源架构

项目支持 **80+ 种不同的 DEX 协议**，包括：
- **Uniswap 系列**: V1, V2, V3, V4
- **Curve 系列**: 稳定币池、元池、tricrypto 等
- **Balancer 系列**: V1, V2, V3 各种池类型
- **其他主流协议**: Aave, Compound, PancakeSwap 等

每个协议都是独立的模块，遵循统一的接口规范。

### 3. 数据模型设计

#### Pool 实体
```go
type Pool struct {
    Address      string       `json:"address"`
    ReserveUsd   float64      `json:"reserveUsd"`
    SwapFee      float64      `json:"swapFee"`
    Exchange     string       `json:"exchange"`
    Type         string       `json:"type"`
    Tokens       []*PoolToken `json:"tokens"`
    Reserves     PoolReserves `json:"reserves"`
    Extra        string       `json:"extra"`        // 协议特定数据
    StaticExtra  string       `json:"staticExtra"`  // 静态配置数据
}
```

#### 代币实体
```go
type PoolToken struct {
    Address   string `json:"address"`
    Symbol    string `json:"symbol"`
    Decimals  uint8  `json:"decimals"`
    Swappable bool   `json:"swappable"`
}
```

### 4. 性能优化设计

#### 新旧版本对比
- **旧版本 (`pkg/source/`)**: 使用 `big.Int`，性能较低
- **新版本 (`pkg/liquidity-source/`)**: 使用 `uint256.Int`，性能显著提升

#### 状态克隆机制
```go
// 支持池状态克隆，用于回滚和并发安全
CloneState() IPoolSimulator
```

### 5. 工厂模式注册机制

项目使用工厂模式来注册和创建流动性源：

```go
// 注册池模拟器工厂
var _ = pool.RegisterFactory1(DexTypeUniswapV3, NewPoolSimulator)

// 注册池列表更新器工厂  
var _ = poollist.RegisterFactoryCEG(DexTypeUniswapV3, NewPoolsListUpdater)
```

### 6. 数据源集成

#### 多种数据源支持
- **以太坊 RPC**: 获取链上状态
- **GraphQL 子图**: 查询历史数据
- **区块链工具包**: 处理区块和交易

#### 实时数据同步
- **事件监听**: 基于日志事件更新池状态
- **定时轮询**: 定期刷新池信息
- **增量更新**: 只获取新增或变更的数据

## 架构优势

### 1. **高度模块化**
- 每个 DEX 协议都是独立模块
- 核心接口与具体实现分离
- 易于添加新的流动性源

### 2. **高性能设计**
- 使用 `uint256.Int` 替代 `big.Int`
- 支持并发处理
- 状态克隆避免锁竞争

### 3. **可扩展性强**
- 支持 80+ 种不同协议
- 统一的接口规范
- 工厂模式便于扩展

### 4. **数据一致性**
- 实时同步链上状态
- 支持状态回滚
- 错误处理机制完善

### 5. **类型安全**
- 强类型的 Go 语言
- 完整的接口定义
- 编译时错误检查

## 技术栈

- **语言**: Go 1.25
- **区块链**: Ethereum, 多链支持
- **数学库**: uint256, uniswap-sdk
- **网络**: ethrpc, graphql
- **序列化**: goccy/go-json, msgpack

## 设计模式应用

1. **接口模式**: 定义统一的协议接口
2. **工厂模式**: 动态创建流动性源实例
3. **策略模式**: 不同协议的不同计算策略
4. **观察者模式**: 监听链上事件更新状态
5. **克隆模式**: 支持状态的深拷贝

这个架构设计体现了现代 DeFi 聚合器的核心需求：**高性能、可扩展、可维护**。通过统一的接口抽象和插件化的实现，项目能够灵活适应不断发展的 DeFi 生态系统。