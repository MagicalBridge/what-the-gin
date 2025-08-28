## 🔍 Go模块系统的工作原理

在Go模块系统中，`require`和`replace`有不同的作用：

### 1. **`require`声明依赖关系**

```go
require (
    github.com/KyberNetwork/kyberswap-dex-lib v0.0.0-00010101000000-000000000000
)
```
- 告诉Go："我的项目需要使用这个包"
- 定义了依赖的版本要求
- 是依赖声明，必须存在

### 2. **`replace` 指定查找位置**
```go
replace github.com/KyberNetwork/kyberswap-dex-lib => ../kyberswap-dex-lib
```
- 告诉Go："不要从远程仓库下载，去这个本地路径找代码"
- 只是改变查找位置，不是依赖声明
- 是可选的指令

## 📝 完整的工作流程

1. **Go读取`require`**: "哦，这个项目需要kyberswap-dex-lib"
2. **Go读取`replace`**: "好的，我不去GitHub下载，而是去`../kyberswap-dex-lib`找"
3. **Go加载本地代码**: 使用您本地的kyberswap-dex-lib代码

## 🚫 如果只有`replace`没有`require`会怎样？
Go给出了明确的错误信息：

```
module github.com/KyberNetwork/kyberswap-dex-lib provides package...
and is replaced but not required
```
翻译：**"模块被替换了，但没有被声明为依赖"**

## ✅ 总结：为什么需要这两行配置

### 🎯 **正确的配置需要两部分**

```go
// 第一部分：声明依赖
require (
    github.com/KyberNetwork/kyberswap-dex-lib v0.0.0-00010101000000-000000000000
)

// 第二部分：指定本地位置  
replace github.com/KyberNetwork/kyberswap-dex-lib => ../kyberswap-dex-lib
```

### 🔍 **各自的作用**

1. **`require` = "我需要这个包"**
   - 必须声明，告诉Go这是项目依赖
   - `v0.0.0-00010101000000-000000000000` 是本地开发的特殊版本号

2. **`replace` = "去这里找代码"**
   - 可选指令，改变查找位置
   - 指向您本地的kyberswap-dex-lib目录

### 💡 **类比理解**

想象您在餐厅点餐：
- **`require`** = 向服务员说"我要一份牛排"（声明需求）
- **`replace`** = 说"但是要厨房特制的，不要标准款"（指定特殊来源）

### 🎉 **现在的好处**

✅ 可以修改`../kyberswap-dex-lib/`中的任何代码  
✅ 修改立即生效，无需重新下载  
✅ 完美的本地调试环境  
✅ 避免了文件冲突（测试文件在`tests/`目录）