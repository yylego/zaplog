<!-- TEMPLATE (EN) BEGIN: BADGES -->

[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/zaplog/release.yml?branch=main&label=BUILD)](https://github.com/yylego/zaplog/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/zaplog)](https://pkg.go.dev/github.com/yylego/zaplog)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/zaplog/main.svg)](https://coveralls.io/github/yylego/zaplog?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.22%2B-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/zaplog.svg)](https://github.com/yylego/zaplog/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/zaplog)](https://goreportcard.com/report/github.com/yylego/zaplog)

<!-- TEMPLATE (EN) CLOSE: BADGES -->

# ZapLog - Flexible and High-Performance Logging in Go

ZapLog is a lightweight, flexible logging package designed to support Go applications, built on top of the fast and structured logging pkg [zap](https://github.com/uber-go/zap).

---

<!-- TEMPLATE (EN) BEGIN: LANGUAGE NAVIGATION -->

## CHINESE README

[中文说明](README.zh.md)

<!-- TEMPLATE (EN) CLOSE: LANGUAGE NAVIGATION -->

## Installation

```bash
go get github.com/yylego/zaplog
```

## Quick Start

### Package-Wide Logs

`zaplog.LOG` is the structured log, and `zaplog.SUG` is the sugared one with printf style:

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

⬆️ **Source:** [Source](internal/demos/demo1x/main.go)

### Custom Config with SetLog

Build a log from `Config`, then swap each package-wide log (`LOG`, `SUG`, `LOGS`, `ZAPS`) in one line. Do it at startup:

```go
package main

import (
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func main() {
	// Build a log from Config, then swap the package-wide logs in one line
	cfg := zaplog.NewConfig().WithLevel(zapcore.InfoLevel)
	zaplog.SetLog(zaplog.MustNewLog(cfg).With(zap.String("service", "demo")))

	zaplog.LOG.Debug("not printed, below INFO")
	zaplog.LOG.Info("abc", zap.String("xyz", "uvw"))
	zaplog.SUG.Infof("abc xyz=%v", "uvw")
}
```

⬆️ **Source:** [Source](internal/demos/demo2x/main.go)

To route `zaplog.LOG`, `zap.L()` and `slog.Default()` to the same log, use `ReplaceGlobals` at startup, before deriving sub logs. Instances derived before it runs keep the old log. Go's `slog.SetDefault` also routes standard `log.Print` output to this log. The returned function restores these defaults, including the standard log output and flags:

```go
restore := zaplog.ReplaceGlobals(zaplog.MustNewLog(cfg))
defer restore()
```

### Stack Skip in Wrapping Functions

A wrapping function that logs on behalf of the code that calls it uses `zaplog.LOGS.Skip1`, so the log points at the line that calls that function:

```go
package main

import (
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
)

func main() {
	// The log reports this line
	zaplog.LOG.Info("direct log", zap.String("xyz", "uvw"))

	// The log reports this line too, not the line inside logStep
	logStep("step one")
}

// logStep is a wrapping function that logs on behalf of the code that calls it
// Skip1 skips logStep itself, so the log points at the line that calls logStep
func logStep(step string) {
	zaplog.LOGS.Skip1.Info("step done", zap.String("step", step))
}
```

⬆️ **Source:** [Source](internal/demos/demo3x/main.go)

`LOGS.Skip0` to `LOGS.Skip4` come prebuilt, and `LOGS.Skip(n)` covers the depths past 4.

### Panic with the Error Itself

zap panics with the log message string, so `recover()` gets `"write config"` and the error is gone. Add `WithPanicCause` to panic with the error itself, and the PANIC log comes out first as before:

```go
zaplog.LOGS.Skip1.WithOptions(zaplog.WithPanicCause(err)).Panic("write config", zap.Error(err))
```

### Log File Rotation (`zaplumberjack`)

```go
// Write INFO and above into a rotated file, DEBUG and above to stdout
fileOutput := zaplumberjack.NewZapLumberjackFromConfig(zaplumberjack.NewConfig("logs/app.log", zapcore.InfoLevel))
defer func() { _ = fileOutput.Close() }()
stdOutput := zaplumberjack.NewZapLumberjackFromConfig(zaplumberjack.NewConfig("stdout", zapcore.DebugLevel))

zaplog.SetLog(zaplumberjack.GetLogger([]*zaplumberjack.ZapLumberjack{fileOutput, stdOutput}))
```

With the default settings the file rotates at 100 MB and keeps up to 5 old files, each kept 30 days at most, see `zaplumberjack.NewConfig`.

`GetLogger` writes console lines. To write JSON lines, build the log from `NewLoggerConfig`:

```go
zapLog := zaplumberjack.NewLogger(zaplumberjack.NewLoggerConfig(fileOutput, stdOutput).WithEncoding(zaplogs.EncodingJSON).WithDebug(false))
```

### Logs at Startup

This example chooses three outputs: stdout, a file reset on each run, and a file that keeps past logs. Paths and truncation belong to the application. Run it inside `internal/demos/demo4x`, and `log-newest.log` and `log-oldest.log` are created where it runs:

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
	// Keep past logs in log-oldest.log; log-newest.log starts fresh on each run.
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

⬆️ **Source:** [Source](internal/demos/demo4x/main.go)

## Output Format

These settings have distinct roles:

- `Encoding` decides how each line looks: `zaplogs.EncodingConsole` (`"console"`) and `zaplogs.EncodingJSON` (`"json"`). The values are those of zap's own `zap.Config.Encoding`; zap has no constants, so zaplogs names them. `Config.Validate` and `NewZapLog` return errors on unsupported encodings, including those registered into zap. Direct calls to `zaplogs.NewEncoder` with such values panic.
- `Level` takes zap's own `zapcore.Level`. Values such as `zapcore.InvalidLevel` compile, but `Config.Validate` and `NewZapLog` reject them with an error; `zaplumberjack.NewZapLumberjack` panics on invalid levels. Configs with no output path, with no file name, and with a negative `Skip` are rejected as well.
- `Debug` switches development mode and leaves the line format alone.

The same `LOG.Info("hello", zap.String("k", "v"))` in each encoding:

```text
console: 2026-01-02T15:04:05.000+0800	INFO	demo/main.go:15:main.run	hello	{"k": "v"}
json:    {"level":"INFO","ts":"2026-01-02T15:04:05.000+0800","caller":"demo/main.go:15","msg":"hello","k":"v"}
```

| Setting    | `true` / `EncodingConsole`                               | `false` / `EncodingJSON`                                    |
| ---------- | -------------------------------------------------------- | ----------------------------------------------------------- |
| `Encoding` | Tab-separated text, code position with the function name | One JSON object each line, keys `level` `ts` `caller` `msg` |
| `Debug`    | Stack trace from WARN, `DPanic` panics                   | Stack trace from ERROR, `DPanic` just logs                  |

Each log is kept in both modes: zaplog turns off zap's sampling, which would drop repeats past 100 each second.

Defaults: `zaplog.LOG`, `zaplog.NewConfig()`, `zaplumberjack.GetLogger` and `zaplumberjack.NewLoggerConfig` each write console lines with `Debug` on.

## Advanced Usage

### 1. **Basic Logging**

You can log messages with key-value pairs using `zaplog.LOG`:

```go
zaplog.LOG.Debug("Debug message", zap.String("key", "value"))
zaplog.LOG.Error("Error message", zap.Error(errors.New("error")))
```

### 2. **Logging Multiple Key-Value Pairs**

Pass multiple key-value pairs to include multiple fields in one log statement:

```go
zaplog.LOG.Debug("Debug message", zap.String("key1", "value1"), zap.Int("key2", 2))
zaplog.LOG.Error("Error message", zap.Int("key1", 1), zap.Error(errors.New("error")))
```

### 3. **Using `SugaredLogger`**

Use `zaplog.SUG` to make simple logs. The methods ending with `w` take key-value pairs, and the ones ending with `f` take a format:

```go
zaplog.SUG.Debugw("Simplified log", "key1", "value1", "key2", 2)
zaplog.SUG.Errorf("Simplified error: %v", errors.New("error"))
```

### 4. **Creating Sub-Loggers (SubZap)**

Create sub-loggers with default fields to add extra context, making logs more informative. Use `SubZap` and `NewZap` to create sub-loggers:

#### SubLogger Creation with `SubZap`:

```go
zp := zaplog.LOGGER.SubZap(zap.String("module", "abc"), zap.String("key", "value"))
zp.LOG.Debug("Sub-log message", zap.Int("a", 1))
zp.SUG.Errorw("Simplified sub-log error", "code", 1)
```

#### SubLogger Creation with `NewZap`:

```go
zp := zaplog.LOGGER.NewZap("module", "abc", zap.String("key", "value"))
zp.LOG.Debug("Sub-log message 2", zap.Int("a", 2))
```

### 5. **Handling Multiple Arguments in Sugared Logger**

With `SugaredLogger`, you can pass various argument types, including arrays and slices. The methods ending with `ln` put a space between each two arguments; `Debug` and the like add no space next to a string, so `Debug("abc", 1)` prints `abc1`:

```go
zaplog.SUG.Debugln("Debug message", 1, 2, 3)
zaplog.SUG.Debugln([]int{0, 1, 2})
```

---

<!-- TEMPLATE (EN) BEGIN: STANDARD PROJECT FOOTER -->
<!-- VERSION 2025-11-25 03:52:28.131064 +0000 UTC -->

## 📄 License

MIT License - see [LICENSE](LICENSE).

---

## 💬 Contact & Feedback

Contributions are welcome! Report bugs, suggest features, and contribute code:

- 🐛 **Mistake reports?** Open an issue on GitHub with reproduction steps
- 💡 **Fresh ideas?** Create an issue to discuss
- 📖 **Documentation confusing?** Report it so we can improve
- 🚀 **Need new features?** Share the use cases to help us understand requirements
- ⚡ **Performance issue?** Help us optimize through reporting slow operations
- 🔧 **Configuration problem?** Ask questions about complex setups
- 📢 **Follow project progress?** Watch the repo to get new releases and features
- 🌟 **Success stories?** Share how this package improved the workflow
- 💬 **Feedback?** We welcome suggestions and comments

---

## 🔧 Development

New code contributions, follow this process:

1. **Fork**: Fork the repo on GitHub (using the webpage UI).
2. **Clone**: Clone the forked project (`git clone https://github.com/yourname/repo-name.git`).
3. **Navigate**: Navigate to the cloned project (`cd repo-name`)
4. **Branch**: Create a feature branch (`git checkout -b feature/xxx`).
5. **Code**: Implement the changes, with tests on the main use cases
6. **Testing**: (Golang project) Ensure tests pass (`go test ./...`) and follow Go code style conventions
7. **Documentation**: Update documentation to support client-facing changes
8. **Stage**: Stage changes (`git add .`)
9. **Commit**: Commit changes (`git commit -m "Add feature xxx"`)
10. **Push**: Push to the branch (`git push origin feature/xxx`).
11. **PR**: Open a merge request on GitHub (on the GitHub webpage) with detailed description.

Please ensure tests pass and include relevant documentation updates.

---

## 🌟 Support

Welcome to contribute to this project via submitting merge requests and reporting issues.

**Project Support:**

- ⭐ **Give GitHub stars** if this project helps you
- 🤝 **Share with teammates** and (golang) programming friends
- 📝 **Write tech blogs** about development tools and workflows - we provide content writing support
- 🌟 **Join the ecosystem** - committed to supporting open source and the (golang) development scene

**Have Fun Coding with this package!** 🎉🎉🎉

<!-- TEMPLATE (EN) CLOSE: STANDARD PROJECT FOOTER -->
