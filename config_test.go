package zaplog_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/zaplog"
	"github.com/yylego/zaplog/zaplogs"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// TestNewConfig checks the defaults: console lines, debug mode on, DEBUG and above, stdout, no skip
// TestNewConfig 检查默认值：控制台格式、开启调试模式、DEBUG 及以上、输出到 stdout、不跳过调用栈
func TestNewConfig(t *testing.T) {
	require.Equal(t, &zaplog.Config{
		Encoding:    zaplogs.EncodingConsole,
		Debug:       true,
		Level:       zapcore.DebugLevel,
		OutputPaths: []string{"stdout"},
		Skip:        0,
	}, zaplog.NewConfig())
}

// TestNewZapConfig checks the Config values reach zap.Config, with sampling off in both debug and production configs
// TestNewZapConfig 检查 Config 的各项设置能传到 zap.Config，开发和生产两种配置都关掉了采样
func TestNewZapConfig(t *testing.T) {
	{
		config := zaplog.NewZapConfig(zaplog.NewConfig())
		require.Equal(t, "console", config.Encoding)
		require.True(t, config.Development)
		require.Nil(t, config.Sampling)
		require.Equal(t, zapcore.DebugLevel, config.Level.Level())
		require.Equal(t, []string{"stdout"}, config.OutputPaths)
	}
	{
		config := zaplog.NewZapConfig(zaplog.NewConfig().WithEncoding(zaplogs.EncodingJSON).WithDebug(false).WithLevel(zapcore.InfoLevel))
		require.Equal(t, "json", config.Encoding)
		require.False(t, config.Development)
		require.Nil(t, config.Sampling)
		require.Equal(t, zapcore.InfoLevel, config.Level.Level())
		require.Equal(t, []string{"stdout"}, config.OutputPaths)
	}
}

// TestConfig_SetOutputPaths checks the paths replace the old ones without repeats, and a blank list does not pass Validate
// TestConfig_SetOutputPaths 检查新路径替换旧路径并去重，空列表通不过 Validate
func TestConfig_SetOutputPaths(t *testing.T) {
	cfg := zaplog.NewConfig().SetOutputPaths([]string{"logs/a.log", "logs/b.log", "logs/a.log"})
	require.Equal(t, []string{"logs/a.log", "logs/b.log"}, cfg.OutputPaths)

	require.Error(t, cfg.SetOutputPaths([]string{}).Validate())
}

func TestConfig_AddOutputPaths(t *testing.T) {
	tempRoot := t.TempDir()
	path := filepath.Join(tempRoot, "test.log")
	t.Log(path)

	cfg := zaplog.NewConfig().AddOutputPaths(path)

	logger, err := zaplog.NewZapLog(cfg)
	require.NoError(t, err)

	logger.Info("perfect zaplog implementation", zap.String("status", "success"))

	// https://github.com/uber-go/zap/issues/991
	// Skip sync to avoid stdout sync errors - it's not the fault of this code, even Google's package has this quirk
	// Sometimes the best solution is to accept what we cannot change and focus on what is important
	// 跳过 sync 以避免 stdout 同步错误 - 这不是我们的锅，连谷歌的库都有这个毛病
	// 有时候最好的解决方案就是接受无法改变的，专注于真正重要的事情

	content, err := os.ReadFile(path)
	require.NoError(t, err)
	t.Log(string(content))
	parts := strings.Split(strings.TrimSuffix(string(content), "\n"), "\t") // time, level, code position, message, fields
	require.Len(t, parts, 5)
	require.Equal(t, []string{"INFO", "perfect zaplog implementation", `{"status": "success"}`}, []string{parts[1], parts[3], parts[4]})
}

// TestNewZapLog_NoSampling checks each repeated log is kept with Debug off, zap's production sampling would keep 102 of 300
// TestNewZapLog_NoSampling 检查关闭 Debug 时重复日志一条不丢，zap 生产配置的采样只会留下 300 条里的 102 条
func TestNewZapLog_NoSampling(t *testing.T) {
	path := filepath.Join(t.TempDir(), "repeat.log")
	zapLog, err := zaplog.NewZapLog(zaplog.NewConfig().WithEncoding(zaplogs.EncodingJSON).WithDebug(false).SetOutputPaths([]string{path}))
	require.NoError(t, err)
	for range 300 {
		zapLog.Info("same message")
	}

	content, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, 300, strings.Count(string(content), "\n"))
}

// TestConfig_WithEncoding checks Encoding alone decides the line format, with Debug on and off
// TestConfig_WithEncoding 检查日志格式只由 Encoding 决定，跟 Debug 无关
func TestConfig_WithEncoding(t *testing.T) {
	for _, debug := range []bool{true, false} {
		path := filepath.Join(t.TempDir(), "json.log")
		cfg := zaplog.NewConfig().WithEncoding(zaplogs.EncodingJSON).WithDebug(debug).SetOutputPaths([]string{path})

		zapLog, err := zaplog.NewZapLog(cfg)
		require.NoError(t, err)
		_, _, line, ok := runtime.Caller(0)
		zapLog.Info("hello", zap.String("k", "v")) // Keep this right below runtime.Caller(0) // 必须紧跟在 runtime.Caller(0) 下一行
		require.True(t, ok)

		content, err := os.ReadFile(path)
		require.NoError(t, err)
		var item map[string]any
		require.NoError(t, json.Unmarshal(content, &item), "debug=%v content=%s", debug, content)
		delete(item, "ts") // The time differs each run // 时间每次运行都不同
		require.Equal(t, map[string]any{
			"level":  "INFO",
			"caller": fmt.Sprintf("zaplog/config_test.go:%d", line+1),
			"msg":    "hello",
			"k":      "v",
		}, item)
	}
}

// TestConfig_WithDebug checks Debug decides if DPanic panics
// TestConfig_WithDebug 检查 DPanic 会不会 panic 由 Debug 决定
func TestConfig_WithDebug(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dpanic.log")

	debugLog := zaplog.MustNewLog(zaplog.NewConfig().WithDebug(true).SetOutputPaths([]string{path}))
	require.Panics(t, func() { debugLog.DPanic("debug on") })

	productionLog := zaplog.MustNewLog(zaplog.NewConfig().WithDebug(false).SetOutputPaths([]string{path}))
	require.NotPanics(t, func() { productionLog.DPanic("debug off") })
}

// TestConfig_WithLevel checks DEBUG logs are not written once the minimum is INFO
// TestConfig_WithLevel 检查低于该级别的日志不写出
func TestConfig_WithLevel(t *testing.T) {
	zapLog := zaplog.MustNewLog(zaplog.NewConfig().WithLevel(zapcore.InfoLevel))
	require.False(t, zapLog.Core().Enabled(zapcore.DebugLevel))
	require.True(t, zapLog.Core().Enabled(zapcore.InfoLevel))
}

// TestConfig_WithSkip checks a log made inside a wrapping function with WithSkip(1) reports the line that calls that function
// TestConfig_WithSkip 检查用 WithSkip(1) 的日志在辅助函数里打出时，报告的是调用这个辅助函数的那一行
func TestConfig_WithSkip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "skip.log")
	zapLog := zaplog.MustNewLog(zaplog.NewConfig().WithEncoding(zaplogs.EncodingJSON).WithSkip(1).SetOutputPaths([]string{path}))
	logStep := func() {
		zapLog.Info("step done")
	}
	_, _, line, ok := runtime.Caller(0)
	logStep() // Keep this right below runtime.Caller(0) // 必须紧跟在 runtime.Caller(0) 下一行
	require.True(t, ok)

	content, err := os.ReadFile(path)
	require.NoError(t, err)
	var item map[string]any
	require.NoError(t, json.Unmarshal(content, &item))
	require.Equal(t, fmt.Sprintf("zaplog/config_test.go:%d", line+1), item["caller"])
}

// TestConfig_Validate checks the defaults pass, and values that compile but mean nothing here come back as errors
// TestConfig_Validate 检查默认配置能通过，能编译、但在这里没有意义的值会作为错误返回
func TestConfig_Validate(t *testing.T) {
	require.NoError(t, zaplog.NewConfig().Validate())
	require.Error(t, zaplog.NewConfig().WithEncoding("text").Validate())
	require.Error(t, zaplog.NewConfig().WithLevel(zapcore.InvalidLevel).Validate())
	require.Error(t, zaplog.NewConfig().WithSkip(-1).Validate())
}

// TestNewZapLog_Validate checks NewZapLog returns the Validate error in place of a log
// TestNewZapLog_Validate 检查 NewZapLog 把 Validate 的错误返回，而不是返回日志
func TestNewZapLog_Validate(t *testing.T) {
	_, err := zaplog.NewZapLog(zaplog.NewConfig().WithEncoding("text"))
	require.Error(t, err)

	_, err = zaplog.NewZapLog(zaplog.NewConfig().WithLevel(zapcore.InvalidLevel))
	require.Error(t, err)
}

// TestMustNewLog checks MustNewLog gives the log built from the Config, and panics when the Config fails Validate
// TestMustNewLog 检查 MustNewLog 返回按 Config 创建的日志，配置通不过 Validate 时 panic
func TestMustNewLog(t *testing.T) {
	zapLog := zaplog.MustNewLog(zaplog.NewConfig().WithLevel(zapcore.WarnLevel))
	require.False(t, zapLog.Core().Enabled(zapcore.InfoLevel))
	require.True(t, zapLog.Core().Enabled(zapcore.WarnLevel))

	require.Panics(t, func() { zaplog.MustNewLog(zaplog.NewConfig().WithEncoding("text")) })
}
