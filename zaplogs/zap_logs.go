// Package zaplogs: Zap log functions and encoder configurations
// Provides level parsing, encoder creation, and custom encoders
//
// zaplogs: Zap 日志函数和编码器配置
// 提供级别解析、编码器创建和自定义编码器
package zaplogs

import (
	"runtime"
	"strings"

	"github.com/pkg/errors"
	"github.com/yylego/zaplog/internal/utils"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// ParseLevel converts a string level name to zapcore.Level
// Handles the whole set of zap levels (debug through fatal, case-insensitive); panics on an unknown name
//
// ParseLevel 将字符串级别名称转换为 zapcore.Level
// 支持 zap 全部级别 (debug 到 fatal, 不区分大小写)，未知名称直接 panic
func ParseLevel(level string) zapcore.Level {
	parsed, err := zapcore.ParseLevel(level)
	if err != nil {
		// Unparseable level names panic with context instead of a silent wrong default
		// 无法解析的级别名带上下文直接 panic，而非静默降级
		panic(errors.WithMessagef(err, "cannot parse log level %q", level))
	}
	return parsed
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

// applyCommonEncoderConfig applies the shared zaplog appearance to an EncoderConfig
// ISO8601 time, uppercase level, and a caller encoder (trimmed path in debug, short path in production)
// Keeps the two encoders below in sync without writing these settings twice
//
// applyCommonEncoderConfig 把 zaplog 统一的外观应用到 EncoderConfig
// ISO8601 时间、大写级别，以及 caller 编码器（debug 用裁剪路径，生产用短路径）
// 让下面两个编码器共用这套设置，不用各写一遍
func applyCommonEncoderConfig(encoderConfig *zapcore.EncoderConfig, debug bool) {
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	if debug {
		encoderConfig.EncodeCaller = NewCallerEncoderTrimPath()
	} else {
		encoderConfig.EncodeCaller = zapcore.ShortCallerEncoder
	}
}

// NewDevelopmentEncoder creates console encoder with dev-mode settings
// Uses ISO8601 time format, capital level, and trimmed path
//
// NewDevelopmentEncoder 创建具有开发模式设置的控制台编码器
// 使用 ISO8601 时间格式、大写级别和裁剪路径
func NewDevelopmentEncoder() zapcore.Encoder {
	encoderConfig := zap.NewDevelopmentEncoderConfig()
	applyCommonEncoderConfig(&encoderConfig, true)
	return zapcore.NewConsoleEncoder(encoderConfig)
}

// NewProductionsEncoder creates JSON encoder with production settings
// Uses ISO8601 time format, capital level, and short path
//
// NewProductionsEncoder 创建具有生产设置的 JSON 编码器
// 使用 ISO8601 时间格式、大写级别和短路径
func NewProductionsEncoder() zapcore.Encoder {
	encoderConfig := zap.NewProductionEncoderConfig()
	applyCommonEncoderConfig(&encoderConfig, false)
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
