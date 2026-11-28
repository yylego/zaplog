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

// newEncodedLineLog writes console lines with the given code position encoding (zap calls it EncodeCaller), so the tests can read that column
// newEncodedLineLog 用给定的调用位置编码写控制台格式，测试据此读出调用位置那一列
func newEncodedLineLog(encodeCaller zapcore.CallerEncoder) (*zap.Logger, *bytes.Buffer) {
	encConfig := zap.NewDevelopmentEncoderConfig()
	encConfig.EncodeCaller = encodeCaller
	buf := &bytes.Buffer{}
	core := zapcore.NewCore(zapcore.NewConsoleEncoder(encConfig), zapcore.AddSync(buf), zap.DebugLevel)
	return zap.New(core, zap.AddCaller()), buf
}

// TestNewCallerEncoderTrimPath checks the code position column is the trimmed path, the line and the function name
// TestNewCallerEncoderTrimPath 检查调用位置一列是裁剪后的路径、行号和函数名
func TestNewCallerEncoderTrimPath(t *testing.T) {
	zapLog, buf := newEncodedLineLog(NewCallerEncoderTrimPath())
	_, _, line, ok := runtime.Caller(0)
	zapLog.Info("message with a trimmed source path")
	require.True(t, ok)

	columns := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\t")
	require.Len(t, columns, 4)
	require.Equal(t, fmt.Sprintf("zaplogs/zap_logs_test.go:%d:github.com/yylego/zaplog/zaplogs.TestNewCallerEncoderTrimPath", line+1), columns[2])
	require.Equal(t, "message with a trimmed source path", columns[3])
}

// TestNewCallerEncoderFullPath checks the code position column is the complete path, the line and the function name
// TestNewCallerEncoderFullPath 检查调用位置一列是完整路径、行号和函数名
func TestNewCallerEncoderFullPath(t *testing.T) {
	zapLog, buf := newEncodedLineLog(NewCallerEncoderFullPath())
	_, file, line, ok := runtime.Caller(0)
	zapLog.Info("message with a complete source path")
	require.True(t, ok)

	columns := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\t")
	require.Len(t, columns, 4)
	require.Equal(t, fmt.Sprintf("%s:%d:github.com/yylego/zaplog/zaplogs.TestNewCallerEncoderFullPath", file, line+1), columns[2])
	require.Equal(t, "message with a complete source path", columns[3])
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
