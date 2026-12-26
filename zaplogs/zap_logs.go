// Package zaplogs: Zap log functions and encoding configurations
// Provides the encoding type, validation of log thresholds, encoding setup, and custom encoders
//
// zaplogs: Zap 日志函数和编码器配置
// 提供编码类型、级别校验、编码器创建和自定义编码器
package zaplogs

import (
	"runtime"
	"strings"

	"github.com/pkg/errors"
	"github.com/yylego/zaplog/internal/utils"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Encoding is the line format of a log, the values are those of zap.Config.Encoding
// zap writes them as plain strings with no constants, so the two constants below just name them
// zap also accepts encodings registered via zap.RegisterEncoder, zaplog defines the appearance of these two alone
//
// Encoding 是日志的行格式，取值就是 zap.Config.Encoding 的值
// zap 只写成字符串、没有定义常量，下面两个常量只是给它们起名字
// zap 还接受用 zap.RegisterEncoder 注册的编码，zaplog 只为这两种定了外观
type Encoding string

const (
	EncodingConsole Encoding = "console" // Tab-separated text, the code position ends with the function name // Tab 分隔的文本，代码位置末尾带函数名
	EncodingJSON    Encoding = "json"    // One JSON object each line, keys level, ts, caller, msg // 每行一个 JSON 对象，键是 level、ts、caller、msg
)

// Validate returns an error when the encoding is not EncodingConsole and not EncodingJSON
// Validate 在编码既不是 EncodingConsole 也不是 EncodingJSON 时返回错误
func (e Encoding) Validate() error {
	switch e {
	case EncodingConsole, EncodingJSON:
		return nil
	default:
		return errors.Errorf(`unknown encoding %q, zaplog takes "console" and "json"`, string(e))
	}
}

// ValidateLevel returns an error when level is not one of zap's levels, DebugLevel through FatalLevel
// zapcore.Level is an int type, so zapcore.InvalidLevel and zapcore.Level(9) compile but mean nothing
//
// ValidateLevel 在 level 不是 zap 的级别（DebugLevel 到 FatalLevel）时返回错误
// zapcore.Level 是整数类型，zapcore.InvalidLevel、zapcore.Level(9) 都能编译，但没有意义
func ValidateLevel(level zapcore.Level) error {
	if level < zapcore.DebugLevel || level > zapcore.FatalLevel {
		return errors.Errorf("unknown level %d, zap has DebugLevel (%d) through FatalLevel (%d)", int8(level), int8(zapcore.DebugLevel), int8(zapcore.FatalLevel))
	}
	return nil
}

// NewEncoderConfig returns the zaplog appearance of one encoding, the single place that decides how a line looks
// Panics when the encoding fails Validate
// Both use ISO8601 timestamps and uppercase names such as INFO, with distinct layouts and code positions:
//
//	console: 2026-01-02T15:04:05.000+0800	INFO	demo/main.go:15:main.run	hello	{"k": "v"}
//	json:    {"level":"INFO","ts":"2026-01-02T15:04:05.000+0800","caller":"demo/main.go:15","msg":"hello","k":"v"}
//
// NewEncoderConfig 返回某种编码的 zaplog 外观，日志行长什么样只在这一处决定
// 编码通不过 Validate 时 panic
// 两种都用 ISO8601 时间和大写级别，区别在排版和调用位置，见上面的样例
func NewEncoderConfig(encoding Encoding) zapcore.EncoderConfig {
	if err := encoding.Validate(); err != nil {
		panic(errors.WithMessage(err, "new encoder config is wrong"))
	}
	var encoderConfig zapcore.EncoderConfig
	if encoding == EncodingJSON {
		encoderConfig = zap.NewProductionEncoderConfig()
		encoderConfig.EncodeCaller = zapcore.ShortCallerEncoder // file:line
	} else {
		encoderConfig = zap.NewDevelopmentEncoderConfig()
		encoderConfig.EncodeCaller = NewCallerEncoderTrimPath() // file:line:function
	}
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	return encoderConfig
}

// NewEncoder creates a zapcore.Encoder with the chosen encoding, see NewEncoderConfig
// NewEncoder 创建某种编码的编码器，见 NewEncoderConfig
func NewEncoder(encoding Encoding) zapcore.Encoder {
	encoderConfig := NewEncoderConfig(encoding)
	if encoding == EncodingJSON {
		return zapcore.NewJSONEncoder(encoderConfig)
	}
	return zapcore.NewConsoleEncoder(encoderConfig)
}

// NewCallerEncoderTrimPath encodes the trimmed file path and function name
// Output format: "file.go:line:package.function"
//
// NewCallerEncoderTrimPath 创建带有裁剪文件路径和函数名的编码器
// 输出格式: "file.go:line:package.function"
func NewCallerEncoderTrimPath() func(caller zapcore.EntryCaller, enc zapcore.PrimitiveArrayEncoder) {
	return func(caller zapcore.EntryCaller, enc zapcore.PrimitiveArrayEncoder) {
		enc.AppendString(strings.Join([]string{caller.TrimmedPath(), utils.PathUnescape(runtime.FuncForPC(caller.PC).Name())}, ":"))
	}
}

// NewCallerEncoderFullPath encodes the complete file path and function name
// Output format: "/full/path/file.go:line:package.function"
//
// NewCallerEncoderFullPath 创建带有完整文件路径和函数名的编码器
// 输出格式: "/full/path/file.go:line:package.function"
func NewCallerEncoderFullPath() func(caller zapcore.EntryCaller, enc zapcore.PrimitiveArrayEncoder) {
	return func(caller zapcore.EntryCaller, enc zapcore.PrimitiveArrayEncoder) {
		enc.AppendString(strings.Join([]string{caller.FullPath(), utils.PathUnescape(runtime.FuncForPC(caller.PC).Name())}, ":"))
	}
}

// NewLoggerOptionsWithSkip creates log options with stack trace settings
// Debug mode shows stack trace from warn and makes DPanic panic, production shows stack trace from error, the encoding plays no part here
// Panics when skipDepth is negative, since a new log has no skipped frames to take back
//
// NewLoggerOptionsWithSkip 创建带有堆栈跟踪设置的日志选项
// 调试模式从 warn 级别显示堆栈跟踪，并让 DPanic 会 panic，生产模式从 error 级别显示，跟编码无关
// skipDepth 为负数时 panic，新建的日志没有已跳过的层数可以抵消
func NewLoggerOptionsWithSkip(debug bool, skipDepth int) []zap.Option {
	if skipDepth < 0 {
		panic(errors.Errorf("invalid skipDepth value: %d is negative", skipDepth))
	}
	var options = []zap.Option{zap.AddCaller(), zap.AddCallerSkip(skipDepth)}

	if debug {
		options = append(options, zap.AddStacktrace(zapcore.WarnLevel), zap.Development()) // Development makes DPanic panic // Development 让 DPanic 会 panic
	} else {
		options = append(options, zap.AddStacktrace(zapcore.ErrorLevel))
	}

	return options
}
