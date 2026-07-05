// Package zaplumberjack: Zap log integration with lumberjack log rotation
// Provides auto log file rotation based on size, age, and backup count
// Supports multiple log outputs with various levels and auto-splitting
//
// zaplumberjack: Zap 日志与 lumberjack 日志轮转的集成
// 提供基于大小、时间和备份数量的自动日志文件轮转
// 支持多个不同级别的日志输出和自动分割
package zaplumberjack

import (
	"os"

	"github.com/pkg/errors"
	"github.com/yylego/zaplog/zaplogs"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

// Config represents lumberjack configuration with JSON support
// Default JSON config example:
//
//	{
//		"filename": "stdout",
//		"max_size": 500,
//		"max_backups": 5,
//		"max_age": 3650,
//		"compress": false,
//		"level": "debug"
//	}
//
// Config 表示支持 JSON 的 lumberjack 配置
// 默认 JSON 配置示例见上
type Config struct {
	Filename   string `json:"filename"`    // Log file path or stdout/stderr // 日志文件路径或 stdout/stderr
	MaxSize    int    `json:"max_size"`    // Max size in megabytes before rotation // 轮转前的最大大小 (MB)
	MaxBackups int    `json:"max_backups"` // Max count of old log files to retain // 保留的旧日志文件最大数量
	MaxAge     int    `json:"max_age"`     // Max days to retain old log files // 保留旧日志文件的最大天数
	Compress   bool   `json:"compress"`    // Whether to compress rotated files // 是否压缩轮转的文件
	Level      string `json:"level"`       // Log level (debug, info, warn, error) // 日志级别
}

// NewConfig creates a new Config with default settings
// MaxSize 500MB, MaxBackups 5, MaxAge 3650 days (10 years), no compression
//
// NewConfig 使用默认设置创建新的 Config
// MaxSize 500MB, MaxBackups 5, MaxAge 3650 天 (10 年), 不压缩
func NewConfig(filename string, level string) *Config {
	return &Config{
		Filename:   filename,
		MaxSize:    500, // 500MB // 500MB
		MaxBackups: 5,
		MaxAge:     3650, // 10 years // 10 年
		Compress:   false,
		Level:      level,
	}
}

// NewZapLumberjackFromConfig creates ZapLumberjack from Config
// NewZapLumberjackFromConfig 从 Config 创建 ZapLumberjack
func NewZapLumberjackFromConfig(cfg *Config) *ZapLumberjack {
	logger := &lumberjack.Logger{
		Filename:   cfg.Filename,
		MaxSize:    cfg.MaxSize,
		MaxBackups: cfg.MaxBackups,
		MaxAge:     cfg.MaxAge,
		Compress:   cfg.Compress,
	}
	return NewZapLumberjack(logger, zaplogs.ParseLevel(cfg.Level))
}

// ZapLumberjack wraps lumberjack.Logger with zap log level
// Combines file rotation with level-based filtering
//
// ZapLumberjack 将 lumberjack.Logger 与 zap 日志级别封装
// 结合文件轮转和基于级别的过滤
type ZapLumberjack struct {
	Logger *lumberjack.Logger // Lumberjack logger instance // Lumberjack 日志实例
	Level  zapcore.Level      // Minimum log level // 最低日志级别
}

// NewZapLumberjack creates a new ZapLumberjack instance
// NewZapLumberjack 创建新的 ZapLumberjack 实例
func NewZapLumberjack(logger *lumberjack.Logger, level zapcore.Level) *ZapLumberjack {
	return &ZapLumberjack{
		Logger: logger,
		Level:  level,
	}
}

// Close closes the lumberjack log instance
// Safe to call multiple times, subsequent calls are no-op
//
// Close 关闭 lumberjack 日志实例
// 可以安全多次调用，后续调用不会有任何效果
func (cfg *ZapLumberjack) Close() error {
	if err := cfg.Logger.Close(); err != nil {
		return errors.WithMessage(err, "close lumberjack is wrong")
	}
	return nil
}

// GetLogger creates a log that outputs to multiple destinations with various levels
// Supports auto log rotation when file exceeds size limit
// Also supports stdout and stderr as output destinations
//
// GetLogger 创建输出到多个不同级别目标的日志实例
// 支持文件超过大小限制时自动轮转
// 同时支持 stdout 和 stderr 作为输出目标
func GetLogger(configs []*ZapLumberjack) *zap.Logger {
	return NewLogger(configs, true, 0)
}

// NewLogger creates a log with custom settings
// skipDepth is handled inside, pass 0 in most cases
//
// NewLogger 使用自定义设置创建日志实例
// skipDepth 已在内部处理，通常传 0 即可
func NewLogger(configs []*ZapLumberjack, debug bool, skipDepth int) *zap.Logger {
	if len(configs) == 0 {
		panic(errors.New("no configs given, need at least one"))
	}
	tee := NewZapTee(configs, zaplogs.NewEncoder(debug))
	options := zaplogs.NewLoggerOptionsWithSkip(debug, skipDepth)
	zapLog := zap.New(tee, options...)
	return zapLog
}

// NewZapTee creates a Tee Core that outputs to multiple lumberjack logs
// Enables level-based and paginated logging across multiple destinations
//
// NewZapTee 创建输出到多个 lumberjack 日志实例的 Tee Core
// 实现跨多个目标的基于级别和分页的日志记录
func NewZapTee(configs []*ZapLumberjack, encoder zapcore.Encoder) zapcore.Core {
	cores := make([]zapcore.Core, 0)
	for _, cfg := range configs {
		switch cfg.Logger.Filename {
		case "stdout":
			cores = append(cores, zapcore.NewCore(encoder, os.Stdout, cfg.Level))
		case "stderr":
			cores = append(cores, zapcore.NewCore(encoder, os.Stderr, cfg.Level))
		default:
			cores = append(cores, zapcore.NewCore(encoder, zapcore.AddSync(cfg.Logger), cfg.Level))
		}
	}
	tee := zapcore.NewTee(cores...)
	return tee
}
