package zaplogs

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// iso8601Layout is the time layout of zapcore.ISO8601TimeEncoder
// iso8601Layout 是 zapcore.ISO8601TimeEncoder 的时间格式
const iso8601Layout = "2006-01-02T15:04:05.000Z0700"

// writeOneLine logs one INFO line through the encoder, and returns the line and the code position "file:line" where it logs
// writeOneLine 用这个编码器打一条 INFO 日志，返回这一行和打日志那一处的代码位置 "文件:行号"
func writeOneLine(t *testing.T, encoder zapcore.Encoder) (string, string) {
	var buf bytes.Buffer
	zapLog := zap.New(zapcore.NewCore(encoder, zapcore.AddSync(&buf), zap.DebugLevel), zap.AddCaller())
	_, _, line, ok := runtime.Caller(0)
	zapLog.Info("hello", zap.String("k", "v")) // Keep this right below runtime.Caller(0) // 必须紧跟在 runtime.Caller(0) 下一行
	require.True(t, ok)
	t.Log(buf.String())
	return strings.TrimSpace(buf.String()), fmt.Sprintf("zaplogs/zap_logs_test.go:%d", line+1)
}

func TestNewEncoder_Console(t *testing.T) {
	line, position := writeOneLine(t, NewEncoder(EncodingConsole))
	parts := strings.Split(line, "\t") // time, level, code position, message, fields
	require.Len(t, parts, 5)
	_, err := time.Parse(iso8601Layout, parts[0])
	require.NoError(t, err)
	require.Equal(t, []string{
		"INFO",
		position + ":github.com/yylego/zaplog/zaplogs.writeOneLine", // console position ends with the function name
		"hello",
		`{"k": "v"}`,
	}, parts[1:])
}

func TestNewEncoder_JSON(t *testing.T) {
	line, position := writeOneLine(t, NewEncoder(EncodingJSON))
	var item map[string]any
	require.NoError(t, json.Unmarshal([]byte(line), &item))

	ts, ok := item["ts"].(string)
	require.True(t, ok)
	_, err := time.Parse(iso8601Layout, ts)
	require.NoError(t, err)
	delete(item, "ts")

	require.Equal(t, map[string]any{
		"level":  "INFO",
		"caller": position, // json position is just file:line
		"msg":    "hello",
		"k":      "v",
	}, item)
}

func TestNewEncoderConfig_Unknown(t *testing.T) {
	require.Panics(t, func() { NewEncoderConfig("text") })
}

func TestEncoding_Validate(t *testing.T) {
	require.NoError(t, EncodingConsole.Validate())
	require.NoError(t, EncodingJSON.Validate())
	// zap takes a registered encoding too, zaplog defines no appearance of it
	// zap 还接受注册过的编码，zaplog 没有为它定外观
	require.Error(t, Encoding("text").Validate())
}

func TestValidateLevel(t *testing.T) {
	for _, level := range []zapcore.Level{zapcore.DebugLevel, zapcore.InfoLevel, zapcore.WarnLevel, zapcore.ErrorLevel, zapcore.DPanicLevel, zapcore.PanicLevel, zapcore.FatalLevel} {
		require.NoError(t, ValidateLevel(level))
	}
	// zapcore.Level is an int type, these compile but are not zap levels
	// zapcore.Level 是整数类型，这些能编译但不是 zap 的级别
	require.Error(t, ValidateLevel(zapcore.InvalidLevel))
	require.Error(t, ValidateLevel(zapcore.Level(-5)))
}

func TestNewCallerEncoderTrimPath(t *testing.T) {
	encoderFunc := NewCallerEncoderTrimPath()
	require.NotNil(t, encoderFunc)

	encConfig := zap.NewDevelopmentEncoderConfig()
	encConfig.EncodeCaller = encoderFunc
	enc := zapcore.NewConsoleEncoder(encConfig)
	core := zapcore.NewCore(enc, zapcore.AddSync(os.Stdout), zap.DebugLevel)
	logger := zap.New(core, zap.AddCaller())

	logger.Debug("This is a debug message with custom caller encoder")
	logger.Info("This is an info message with custom caller encoder")
	logger.Warn("This is a warning message with custom caller encoder")
	logger.Error("This is an error message with custom caller encoder")
}

func TestNewCallerEncoderFullPath(t *testing.T) {
	encoderFunc := NewCallerEncoderFullPath()
	require.NotNil(t, encoderFunc)

	encConfig := zap.NewDevelopmentEncoderConfig()
	encConfig.EncodeCaller = encoderFunc
	enc := zapcore.NewConsoleEncoder(encConfig)
	core := zapcore.NewCore(enc, zapcore.AddSync(os.Stdout), zap.DebugLevel)
	logger := zap.New(core, zap.AddCaller())

	logger.Debug("This is a debug message with custom caller encoder")
	logger.Info("This is an info message with custom caller encoder")
	logger.Warn("This is a warning message with custom caller encoder")
	logger.Error("This is an error message with custom caller encoder")
}

func TestNewLoggerOptionsWithSkip(t *testing.T) {
	options := NewLoggerOptionsWithSkip(true, 1)
	core := zapcore.NewCore(
		zapcore.NewConsoleEncoder(zap.NewDevelopmentEncoderConfig()),
		zapcore.AddSync(os.Stdout),
		zap.DebugLevel,
	)
	logger := zap.New(core, options...)
	require.NotNil(t, logger)
	logger.Debug("This is a debug message with custom options")
	logger.Info("This is an info message with custom options")
	logger.Warn("This is a warning message with custom options")
	logger.Error("This is an error message with custom options")
}
