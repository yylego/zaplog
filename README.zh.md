<!-- TEMPLATE (ZH) BEGIN: BADGES -->

[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/zaplog/release.yml?branch=main&label=BUILD)](https://github.com/yylego/zaplog/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/zaplog)](https://pkg.go.dev/github.com/yylego/zaplog)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/zaplog/main.svg)](https://coveralls.io/github/yylego/zaplog?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.22%2B-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/zaplog.svg)](https://github.com/yylego/zaplog/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/zaplog)](https://goreportcard.com/report/github.com/yylego/zaplog)

<!-- TEMPLATE (ZH) CLOSE: BADGES -->

# ZapLog - 灵活且高性能的 Go 日志包

ZapLog 是一个轻量级、灵活的 Go 日志包，基于快速且结构化的日志库 [zap](https://github.com/uber-go/zap) 构建。

---

<!-- TEMPLATE (ZH) BEGIN: LANGUAGE NAVIGATION -->

## 英文文档

[ENGLISH README](README.md)

<!-- TEMPLATE (ZH) CLOSE: LANGUAGE NAVIGATION -->

## 安装

```bash
go get github.com/yylego/zaplog
```

## 快速开始

### 包级日志

`zaplog.LOG` 是结构化日志，`zaplog.SUG` 是支持 printf 风格的 sugared 日志：

```go
package main

import (
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
)

func main() {
	{
		zaplog.LOG.Info("abc", zap.String("xyz", "uvw"))
		zaplog.LOG.Error("abc", zap.String("xyz", "uvw"))
		zaplog.LOG.Debug("abc", zap.String("xyz", "uvw"))
		zaplog.LOG.Warn("abc", zap.String("xyz", "uvw"))
	}
	{
		zaplog.SUG.Infof("abc xyz=%v", "uvw")
		zaplog.SUG.Errorf("abc xyz=%v", "uvw")
		zaplog.SUG.Debugf("abc xyz=%v", "uvw")
		zaplog.SUG.Warnf("abc xyz=%v", "uvw")
	}
}
```

⬆️ **源码:** [源码](internal/demos/demo1x/main.go)

### 用 SetLog 自定义配置

用 `Config` 创建日志，再一行替换全部包级日志（`LOG`、`SUG`、`LOGS`、`ZAPS`），在程序启动时调用：

```go
package main

import (
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func main() {
	// 用 Config 创建日志，再一行替换包级日志
	cfg := zaplog.NewConfig().WithLevel(zapcore.InfoLevel)
	zaplog.SetLog(zaplog.MustNewLog(cfg).With(zap.String("service", "demo")))

	zaplog.LOG.Debug("not printed, below INFO")
	zaplog.LOG.Info("abc", zap.String("xyz", "uvw"))
	zaplog.SUG.Infof("abc xyz=%v", "uvw")
}
```

⬆️ **源码:** [源码](internal/demos/demo2x/main.go)

要让 `zaplog.LOG`、`zap.L()` 和 `slog.Default()` 共用日志，在启动时、派生子日志前调用 `ReplaceGlobals`。已有派生实例不会迁移。Go 的 `slog.SetDefault` 还会让标准库 `log.Print` 输出走这个日志。返回的函数恢复这些默认值，包括标准日志的输出和 flags：

```go
restore := zaplog.ReplaceGlobals(zaplog.MustNewLog(cfg))
defer restore()
```

### 在封装函数里跳过调用栈

替调用方打日志的封装函数用 `zaplog.LOGS.Skip1`，日志就指向调用这个封装函数的那一行：

```go
package main

import (
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
)

func main() {
	// 日志报告的是这一行
	zaplog.LOG.Info("direct log", zap.String("xyz", "uvw"))

	// 日志报告的也是这一行，而不是 logStep 里面的那一行
	logStep("step one")
}

// logStep 是替调用方打日志的封装函数
// Skip1 跳过 logStep 自己这一层，日志就指向调用 logStep 的那一行
func logStep(step string) {
	zaplog.LOGS.Skip1.Info("step done", zap.String("step", step))
}
```

⬆️ **源码:** [源码](internal/demos/demo3x/main.go)

`LOGS.Skip0` 到 `LOGS.Skip4` 可以直接用，更深的用 `LOGS.Skip(n)`。

### 用错误本身 panic

zap 用日志消息字符串 panic，`recover()` 拿到的是 `"write config"`，原来的错误随之丢失。加上 `WithPanicCause` 就用错误本身 panic，PANIC 日志照样先写出来：

```go
zaplog.LOGS.Skip1.WithOptions(zaplog.WithPanicCause(err)).Panic("write config", zap.Error(err))
```

### 日志文件轮转（`zaplumberjack`）

```go
// INFO 及以上写进轮转的文件，DEBUG 及以上打到 stdout
fileOutput := zaplumberjack.NewZapLumberjackFromConfig(zaplumberjack.NewConfig("logs/app.log", zapcore.InfoLevel))
defer func() { _ = fileOutput.Close() }()
stdOutput := zaplumberjack.NewZapLumberjackFromConfig(zaplumberjack.NewConfig("stdout", zapcore.DebugLevel))

zaplog.SetLog(zaplumberjack.GetLogger([]*zaplumberjack.ZapLumberjack{fileOutput, stdOutput}))
```

文件默认到 100 MB 切分一次，最多保留 5 个旧文件，旧文件保留期为 30 天，见 `zaplumberjack.NewConfig`。

`GetLogger` 写的是控制台格式。要写 JSON，用 `NewLoggerConfig` 创建：

```go
zapLog := zaplumberjack.NewLogger(zaplumberjack.NewLoggerConfig(fileOutput, stdOutput).WithEncoding(zaplogs.EncodingJSON).WithDebug(false))
```

### 启动日志

示例选择三个输出目标：stdout、每次运行清空的文件、保留历史日志的文件。路径和清空策略由应用决定。请在 `internal/demos/demo4x` 目录运行，`log-newest.log` 和 `log-oldest.log` 会建在运行时所在的目录：

```go
package main

import (
	"log/slog"
	"os"

	"github.com/yylego/zaplog"
	"github.com/yylego/zaplog/zaplumberjack"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func main() {
	newestPath := "log-newest.log"
	oldestPath := "log-oldest.log"
	// log-oldest.log 保留历史日志，log-newest.log 每次运行重新开始。
	if err := os.Truncate(newestPath, 0); err != nil && !os.IsNotExist(err) {
		panic(err)
	}
	var outputs []*zaplumberjack.ZapLumberjack
	for _, path := range []string{"stdout", newestPath, oldestPath} {
		output := zaplumberjack.NewZapLumberjackFromConfig(zaplumberjack.NewConfig(path, zapcore.DebugLevel))
		outputs = append(outputs, output)
		defer func() {
			if err := output.Close(); err != nil {
				panic(err)
			}
		}()
	}
	restore := zaplog.ReplaceGlobals(zaplumberjack.GetLogger(outputs))
	defer restore()

	zaplog.LOG.Info("zaplog route", zap.String("source", "zaplog"))
	zap.L().Info("zap route", zap.String("source", "zap"))
	slog.Info("slog route", slog.String("source", "slog"))
}
```

⬆️ **源码:** [源码](internal/demos/demo4x/main.go)

## 输出格式

这些设置各有职责：

- `Encoding` 决定每行日志长什么样：`zaplogs.EncodingConsole`（`"console"`）或 `zaplogs.EncodingJSON`（`"json"`）。取值就是 zap 自己的 `zap.Config.Encoding`，zap 没有定义常量，zaplogs 给它们起了名字。`Config.Validate` 和 `NewZapLog` 对不支持的编码返回错误，包括注册进 zap 的编码；直接用这些值调用 `zaplogs.NewEncoder` 则会 panic。
- `Level` 用 zap 自己的 `zapcore.Level`。`zapcore.InvalidLevel` 这类值能编译，但 `Config.Validate` 和 `NewZapLog` 会返回错误；`zaplumberjack.NewZapLumberjack` 遇到无效级别时会 panic。没有输出路径、没有文件名、`Skip` 为负数的配置同样会被拒绝。
- `Debug` 决定开发模式的行为，不影响日志格式。

同一句 `LOG.Info("hello", zap.String("k", "v"))` 在两种格式下：

```text
console: 2026-01-02T15:04:05.000+0800	INFO	demo/main.go:15:main.run	hello	{"k": "v"}
json:    {"level":"INFO","ts":"2026-01-02T15:04:05.000+0800","caller":"demo/main.go:15","msg":"hello","k":"v"}
```

| 设置       | `true` / `EncodingConsole`            | `false` / `EncodingJSON`                             |
| ---------- | ------------------------------------- | ---------------------------------------------------- |
| `Encoding` | Tab 分隔的文本，调用位置带函数名      | 每行一个 JSON 对象，键是 `level` `ts` `caller` `msg` |
| `Debug`    | 从 WARN 起附调用栈，`DPanic` 会 panic | 从 ERROR 起附调用栈，`DPanic` 只打日志               |

两种模式都保留每一条日志：zaplog 关闭 zap 的采样，否则每秒超过 100 条的重复日志会被丢掉。

默认值：`zaplog.LOG`、`zaplog.NewConfig()`、`zaplumberjack.GetLogger`、`zaplumberjack.NewLoggerConfig` 都是控制台格式、开启 `Debug`。

## 进阶用法

### 1. **基础日志打印**

您可以使用 `zaplog.LOG` 记录带有键值对的日志：

```go
zaplog.LOG.Debug("调试信息", zap.String("key", "value"))
zaplog.LOG.Error("错误信息", zap.Error(errors.New("错误")))
```

### 2. **打印多个键值对**

通过传递多个键值对，可以在单条日志语句中打印多个字段：

```go
zaplog.LOG.Debug("调试信息", zap.String("key1", "value1"), zap.Int("key2", 2))
zaplog.LOG.Error("错误信息", zap.Int("key1", 1), zap.Error(errors.New("错误")))
```

### 3. **使用 `SugaredLogger`**

使用 `zaplog.SUG` 简洁地记录日志。以 `w` 结尾的方法接收键值对，以 `f` 结尾的方法接收格式串：

```go
zaplog.SUG.Debugw("简化日志", "key1", "value1", "key2", 2)
zaplog.SUG.Errorf("简化错误: %v", errors.New("错误"))
```

### 4. **创建子日志（SubZap）**

创建带有默认字段的子日志，添加更多上下文信息，使日志更具可读性。使用 `SubZap` 和 `NewZap` 创建子日志：

#### 使用 `SubZap` 创建子日志：

```go
zp := zaplog.LOGGER.SubZap(zap.String("module", "abc"), zap.String("key", "value"))
zp.LOG.Debug("子日志信息", zap.Int("a", 1))
zp.SUG.Errorw("简化子日志错误", "code", 1)
```

#### 使用 `NewZap` 创建子日志：

```go
zp := zaplog.LOGGER.NewZap("module", "abc", zap.String("key", "value"))
zp.LOG.Debug("子日志信息2", zap.Int("a", 2))
```

### 5. **在 SugaredLogger 中处理多参数**

在 `SugaredLogger` 中，您可以传递各种类型的参数，包括数组和切片。以 `ln` 结尾的方法在每两个参数之间加空格；`Debug` 这类方法在字符串旁边不加空格，`Debug("abc", 1)` 打出来是 `abc1`：

```go
zaplog.SUG.Debugln("调试信息", 1, 2, 3)
zaplog.SUG.Debugln([]int{0, 1, 2})
```

---

<!-- TEMPLATE (ZH) BEGIN: STANDARD PROJECT FOOTER -->
<!-- VERSION 2025-11-25 03:52:28.131064 +0000 UTC -->

## 📄 许可证类型

MIT 许可证 - 详见 [LICENSE](LICENSE)。

---

## 💬 联系与反馈

非常欢迎贡献代码！报告 BUG、建议功能、贡献代码：

- 🐛 **问题报告？** 在 GitHub 上提交问题并附上重现步骤
- 💡 **新颖思路？** 创建 issue 讨论
- 📖 **文档疑惑？** 报告问题，帮助我们完善文档
- 🚀 **需要功能？** 分享使用场景，帮助理解需求
- ⚡ **性能瓶颈？** 报告慢操作，协助解决性能问题
- 🔧 **配置困扰？** 询问复杂设置的相关问题
- 📢 **关注进展？** 关注仓库以获取新版本和功能
- 🌟 **成功案例？** 分享这个包如何改善工作流程
- 💬 **反馈意见？** 欢迎提出建议和意见

---

## 🔧 代码贡献

新代码贡献，请遵循此流程：

1. **Fork**：在 GitHub 上 Fork 仓库（使用网页界面）
2. **克隆**：克隆 Fork 的项目（`git clone https://github.com/yourname/repo-name.git`）
3. **导航**：进入克隆的项目（`cd repo-name`）
4. **分支**：创建功能分支（`git checkout -b feature/xxx`）
5. **编码**：实现您的更改，并给主要用法写测试
6. **测试**：（Golang 项目）确保测试通过（`go test ./...`）并遵循 Go 代码风格约定
7. **文档**：面向用户的更改需要更新文档
8. **暂存**：暂存更改（`git add .`）
9. **提交**：提交更改（`git commit -m "Add feature xxx"`）
10. **推送**：推送到分支（`git push origin feature/xxx`）
11. **PR**：在 GitHub 上打开 Merge Request（在 GitHub 网页上）并提供详细描述

请确保测试通过并包含相关的文档更新。

---

## 🌟 项目支持

非常欢迎通过提交 Merge Request 和报告问题来贡献此项目。

**项目支持：**

- ⭐ **给予星标**如果项目对您有帮助
- 🤝 **分享项目**给团队成员和（golang）编程朋友
- 📝 **撰写博客**关于开发工具和工作流程 - 我们提供写作支持
- 🌟 **加入生态** - 致力于支持开源和（golang）开发场景

**祝你用这个包编程愉快！** 🎉🎉🎉

<!-- TEMPLATE (ZH) CLOSE: STANDARD PROJECT FOOTER -->
