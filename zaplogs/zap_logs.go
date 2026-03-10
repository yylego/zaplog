// Package zaplogs: Zap log functions and encoder configurations
// Provides level parsing, encoder creation, and custom encoders
//
// zaplogs: Zap 日志函数和编码器配置
// 提供级别解析、编码器创建和自定义编码器
package zaplogs

import (
	"runtime"
	"strings"

	"github.com/yylego/zaplog/internal/utils"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// ParseLevel converts string level name to zapcore.Level
// Supports debug, info, warn, error, panic (case-insensitive), defaults to info
//
// ParseLevel 将字符串级别名称转换为 zapcore.Level
// 支持 debug, info, warn, error, panic (不区分大小写)，默认为 info
func ParseLevel(level string) zapcore.Level {
	switch strings.ToLower(level) {
	case "debug":
		return zap.DebugLevel
	case "info":
		return zap.InfoLevel
	case "warn":
		return zap.WarnLevel
	case "error":
		return zap.ErrorLevel
	case "panic":
		return zap.PanicLevel
	default:
		return zap.InfoLevel
	}
}

// NewEncoder creates appropriate encoder based on debug mode
// Development mode uses console encoder, production uses JSON encoder
//
// NewEncoder 根据调试模式创建合适的编码器
// 开发模式使用控制台编码器，生产模式使用 JSON 编码器
func NewEncoder(debug bool) zapcore.Encoder {
	if debug {
		return NewDevelopmentEncoder()
	} else {
		return NewProductionsEncoder()
	}
}

// NewDevelopmentEncoder creates console encoder with dev-mode settings
// Uses ISO8601 time format, capital level, and trimmed path
//
// NewDevelopmentEncoder 创建具有开发模式设置的控制台编码器
// 使用 ISO8601 时间格式、大写级别和裁剪路径
func NewDevelopmentEncoder() zapcore.Encoder {
	encoderConfig := zap.NewDevelopmentEncoderConfig()
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	encoderConfig.EncodeCaller = NewCallerEncoderTrimPath()
	return zapcore.NewConsoleEncoder(encoderConfig)
}

// NewProductionsEncoder creates JSON encoder with production settings
// Uses ISO8601 time format, capital level, and short path
//
// NewProductionsEncoder 创建具有生产设置的 JSON 编码器
// 使用 ISO8601 时间格式、大写级别和短路径
func NewProductionsEncoder() zapcore.Encoder {
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	encoderConfig.EncodeCaller = zapcore.ShortCallerEncoder // Default but set explicit // 默认值但显式设置
	return zapcore.NewJSONEncoder(encoderConfig)
}

// NewCallerEncoderTrimPath creates encoder with trimmed file path and function name
// Output format: "file.go:line:package.function"
//
// NewCallerEncoderTrimPath 创建带有裁剪文件路径和函数名的编码器
// 输出格式: "file.go:line:package.function"
func NewCallerEncoderTrimPath() func(caller zapcore.EntryCaller, enc zapcore.PrimitiveArrayEncoder) {
	return func(caller zapcore.EntryCaller, enc zapcore.PrimitiveArrayEncoder) {
		enc.AppendString(strings.Join([]string{caller.TrimmedPath(), utils.PathUnescape(runtime.FuncForPC(caller.PC).Name())}, ":"))
	}
}

// NewCallerEncoderFullPath creates encoder with full file path and function name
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
// Debug mode shows stack trace from warn, production from error
//
// NewLoggerOptionsWithSkip 创建带有堆栈跟踪设置的日志选项
// 调试模式从 warn 级别显示堆栈跟踪，生产模式从 error 级别显示
func NewLoggerOptionsWithSkip(debug bool, skipDepth int) []zap.Option {
	var options = []zap.Option{zap.AddCaller(), zap.AddCallerSkip(skipDepth)}

	if debug {
		options = append(options, zap.AddStacktrace(zapcore.WarnLevel))
	} else {
		options = append(options, zap.AddStacktrace(zapcore.ErrorLevel))
	}

	return options
}
