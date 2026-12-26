package zaplumberjack

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/zaplog/zaplogs"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

func TestNewConfig(t *testing.T) {
	config := NewConfig("stdout", zapcore.DebugLevel)
	data, err := json.MarshalIndent(config, "", "\t")
	require.NoError(t, err)
	t.Log(string(data))
	output := `{
	"filename": "stdout",
	"max_size": 100,
	"max_backups": 5,
	"max_age": 30,
	"compress": false,
	"level": "debug"
}`
	require.Equal(t, output, string(data))

	// A JSON config file writes the level in text form, zapcore.Level reads it back
	// JSON 配置文件里级别写成文字形式，zapcore.Level 能读回来
	var decoded Config
	require.NoError(t, json.Unmarshal([]byte(`{"filename": "logs/app.log", "level": "info"}`), &decoded))
	require.Equal(t, Config{
		Filename: "logs/app.log",
		Level:    zapcore.InfoLevel,
	}, decoded)
}

// TestNewZapLumberjackFromConfig checks the Config values reach the lumberjack log, and the log uses the lowest output threshold
// TestNewZapLumberjackFromConfig 检查 Config 的各项设置能传到 lumberjack 日志，日志按输出目标里最低的级别生效
func TestNewZapLumberjackFromConfig(t *testing.T) {
	cfg := NewConfig("logs/app.log", zapcore.InfoLevel)
	cfg.MaxAge = 7
	out := NewZapLumberjackFromConfig(cfg)
	require.Equal(t, &lumberjack.Logger{
		Filename:   "logs/app.log",
		MaxSize:    100,
		MaxBackups: 5,
		MaxAge:     7,
	}, out.Logger)
	require.Equal(t, zapcore.InfoLevel, out.Level)

	zapLog := NewLogger(NewLoggerConfig(
		NewZapLumberjackFromConfig(NewConfig("stdout", zapcore.WarnLevel)),
		NewZapLumberjackFromConfig(NewConfig("stderr", zapcore.ErrorLevel)),
	).WithEncoding(zaplogs.EncodingJSON).WithDebug(false))
	require.False(t, zapLog.Core().Enabled(zapcore.InfoLevel))
	require.True(t, zapLog.Core().Enabled(zapcore.WarnLevel))
}

// TestNewZapLumberjack_Invalid checks that an unsupported zapcore.Level value and a blank Filename cause a panic during setup
// TestNewZapLumberjack_Invalid 检查能编译、但不是 zap 级别的值，以及空的 Filename，在启动时就 panic
func TestNewZapLumberjack_Invalid(t *testing.T) {
	require.Panics(t, func() {
		NewZapLumberjack(&lumberjack.Logger{}, zapcore.InfoLevel)
	})
	require.Panics(t, func() {
		NewZapLumberjack(&lumberjack.Logger{
			Filename: "stdout",
		}, zapcore.InvalidLevel)
	})
}

// TestNewZapLumberjack checks the file and log threshold are kept, and Close can be called twice
// TestNewZapLumberjack 检查文件和级别原样保存，Close 调用两次也不出错
func TestNewZapLumberjack(t *testing.T) {
	rotatingFile := &lumberjack.Logger{
		Filename: filepath.Join(t.TempDir(), "app.log"),
	}
	out := NewZapLumberjack(rotatingFile, zapcore.WarnLevel)
	require.Same(t, rotatingFile, out.Logger)
	require.Equal(t, zapcore.WarnLevel, out.Level)

	require.NoError(t, out.Close())
	require.NoError(t, out.Close())
}

// TestNewLoggerConfig checks the defaults: console lines, debug mode on, no skip
// TestNewLoggerConfig 检查默认值：控制台格式、开启调试模式、不跳过调用栈
func TestNewLoggerConfig(t *testing.T) {
	out := NewZapLumberjackFromConfig(NewConfig("stdout", zapcore.DebugLevel))
	require.Equal(t, &LoggerConfig{
		Outputs:  []*ZapLumberjack{out},
		Encoding: zaplogs.EncodingConsole,
		Debug:    true,
		Skip:     0,
	}, NewLoggerConfig(out))
}

// TestLoggerConfig_WithEncoding checks EncodingJSON writes one JSON object each line
// TestLoggerConfig_WithEncoding 检查 EncodingJSON 每行写一个 JSON 对象
func TestLoggerConfig_WithEncoding(t *testing.T) {
	out := NewZapLumberjackFromConfig(NewConfig(filepath.Join(t.TempDir(), "app.log"), zapcore.DebugLevel))
	defer func() { require.NoError(t, out.Close()) }()

	zapLog := NewLogger(NewLoggerConfig(out).WithEncoding(zaplogs.EncodingJSON))
	zapLog.Info("hello", zap.String("k", "v"))

	content, err := os.ReadFile(out.Logger.Filename)
	require.NoError(t, err)
	var item map[string]any
	require.NoError(t, json.Unmarshal(content, &item))
	require.Equal(t, "INFO", item["level"])
	require.Equal(t, "hello", item["msg"])
	require.Equal(t, "v", item["k"])
}

// TestLoggerConfig_WithDebug checks Debug decides if DPanic panics, the same as zaplog.Config
// TestLoggerConfig_WithDebug 检查 DPanic 会不会 panic 由 Debug 决定，跟 zaplog.Config 一致
func TestLoggerConfig_WithDebug(t *testing.T) {
	outputs := []*ZapLumberjack{NewZapLumberjackFromConfig(NewConfig("stdout", zapcore.DebugLevel))}

	require.Panics(t, func() {
		NewLogger(NewLoggerConfig(outputs...).WithDebug(true)).DPanic("debug on")
	})
	require.NotPanics(t, func() {
		NewLogger(NewLoggerConfig(outputs...).WithDebug(false)).DPanic("debug off")
	})
}

// TestLoggerConfig_WithSkip checks a log made inside a wrapping function with WithSkip(1) reports the line that calls that function
// TestLoggerConfig_WithSkip 检查用 WithSkip(1) 的日志在辅助函数里打出时，报告的是调用这个辅助函数的那一行
func TestLoggerConfig_WithSkip(t *testing.T) {
	out := NewZapLumberjackFromConfig(NewConfig(filepath.Join(t.TempDir(), "app.log"), zapcore.DebugLevel))
	defer func() { require.NoError(t, out.Close()) }()

	zapLog := NewLogger(NewLoggerConfig(out).WithEncoding(zaplogs.EncodingJSON).WithSkip(1))
	logStep := func() {
		zapLog.Info("step done")
	}
	_, _, line, ok := runtime.Caller(0)
	logStep() // Keep this right below runtime.Caller(0) // 必须紧跟在 runtime.Caller(0) 下一行
	require.True(t, ok)

	content, err := os.ReadFile(out.Logger.Filename)
	require.NoError(t, err)
	var item map[string]any
	require.NoError(t, json.Unmarshal(content, &item))
	require.Equal(t, fmt.Sprintf("zaplumberjack/zap_lumberjack_test.go:%d", line+1), item["caller"])
}

// TestGetLogger checks GetLogger applies each output's threshold, with debug mode on
// TestGetLogger 检查 GetLogger 让每个输出目标从各自的级别起写日志，并开启调试模式
func TestGetLogger(t *testing.T) {
	temp := t.TempDir()
	outputs := []*ZapLumberjack{
		NewZapLumberjackFromConfig(NewConfig(filepath.Join(temp, "debug.log"), zapcore.DebugLevel)),
		NewZapLumberjackFromConfig(NewConfig(filepath.Join(temp, "error.log"), zapcore.ErrorLevel)),
	}
	defer func() {
		for _, out := range outputs {
			require.NoError(t, out.Close())
		}
	}()

	zapLog := GetLogger(outputs)
	require.True(t, zapLog.Core().Enabled(zapcore.DebugLevel))
	require.Panics(t, func() { zapLog.DPanic("debug on") })
}

// TestNewZapTee checks each output gets logs at and above its own threshold
// TestNewZapTee 检查每个输出目标收到从各自级别起的日志
func TestNewZapTee(t *testing.T) {
	temp := t.TempDir()
	debugOutput := NewZapLumberjackFromConfig(NewConfig(filepath.Join(temp, "debug.log"), zapcore.DebugLevel))
	errorOutput := NewZapLumberjackFromConfig(NewConfig(filepath.Join(temp, "error.log"), zapcore.ErrorLevel))
	defer func() {
		require.NoError(t, debugOutput.Close())
		require.NoError(t, errorOutput.Close())
	}()

	zapLog := zap.New(NewZapTee([]*ZapLumberjack{debugOutput, errorOutput}, zaplogs.NewEncoder(zaplogs.EncodingJSON)))
	zapLog.Debug("abc")
	zapLog.Info("123")
	zapLog.Warn("uvw")
	zapLog.Error("xyz")

	require.Equal(t, []string{"abc", "123", "uvw", "xyz"}, readMessages(t, debugOutput.Logger.Filename))
	require.Equal(t, []string{"xyz"}, readMessages(t, errorOutput.Logger.Filename))
}

// readMessages reads a JSON log file and gives the message of each line as written
// readMessages 读取 JSON 日志文件，按顺序返回每一行的消息
func readMessages(t *testing.T, path string) []string {
	content, err := os.ReadFile(path)
	require.NoError(t, err)
	var messages []string
	for _, text := range strings.Split(strings.TrimSuffix(string(content), "\n"), "\n") {
		var item map[string]any
		require.NoError(t, json.Unmarshal([]byte(text), &item))
		message, ok := item["msg"].(string)
		require.True(t, ok)
		messages = append(messages, message)
	}
	return messages
}
