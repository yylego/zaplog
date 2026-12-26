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
//		"max_size": 100,
//		"max_backups": 5,
//		"max_age": 30,
//		"compress": false,
//		"level": "debug"
//	}
//
// Config 表示支持 JSON 的 lumberjack 配置
// 默认 JSON 配置示例见上
type Config struct {
	Filename   string        `json:"filename"`    // Log file path, "stdout" and "stderr" name the standard streams // 日志文件路径，"stdout" 和 "stderr" 表示标准输出和标准错误
	MaxSize    int           `json:"max_size"`    // Max size in megabytes before rotation, 0 means 100 // 轮转前的最大大小 (MB)，0 表示 100
	MaxBackups int           `json:"max_backups"` // Max count of old log files to retain, 0 means no limit // 保留的旧日志文件最大数量，0 表示不限
	MaxAge     int           `json:"max_age"`     // Max days to retain old log files, 0 means no limit // 保留旧日志文件的最大天数，0 表示不限
	Compress   bool          `json:"compress"`    // Compress the rotated files // 是否压缩轮转的文件
	Level      zapcore.Level `json:"level"`       // zap's own level type, JSON takes the text form such as "debug" // zap 自己的级别类型，JSON 里写文字形式，例如 "debug"
}

// NewConfig creates a new Config with default settings
// MaxSize 100MB, MaxBackups 5, MaxAge 30 days, no compression
// The limits keep log files from growing without bound on a long-running service
//
// NewConfig 使用默认设置创建新的 Config
// MaxSize 100MB, MaxBackups 5, MaxAge 30 天，不压缩
// 这组上限让长期运行的服务不会被日志文件占满磁盘
func NewConfig(filename string, level zapcore.Level) *Config {
	return &Config{
		Filename:   filename,
		MaxSize:    100, // 100MB // 100MB
		MaxBackups: 5,
		MaxAge:     30, // 30 days // 30 天
		Compress:   false,
		Level:      level,
	}
}

// NewZapLumberjackFromConfig creates ZapLumberjack from Config
// NewZapLumberjackFromConfig 从 Config 创建 ZapLumberjack
func NewZapLumberjackFromConfig(cfg *Config) *ZapLumberjack {
	rotatingFile := &lumberjack.Logger{
		Filename:   cfg.Filename,
		MaxSize:    cfg.MaxSize,
		MaxBackups: cfg.MaxBackups,
		MaxAge:     cfg.MaxAge,
		Compress:   cfg.Compress,
	}
	return NewZapLumberjack(rotatingFile, cfg.Level)
}

// ZapLumberjack combines lumberjack.Logger with a zap log threshold
// Combines file rotation with filtering against that threshold
//
// ZapLumberjack 将 lumberjack.Logger 与 zap 日志级别封装
// 结合文件轮转和基于级别的过滤
type ZapLumberjack struct {
	Logger *lumberjack.Logger // Lumberjack log instance // Lumberjack 日志实例
	Level  zapcore.Level      // Minimum log threshold // 最低日志级别
}

// NewZapLumberjack creates a new ZapLumberjack instance
// Panics when level is not one of zap's levels, see zaplogs.ValidateLevel
// Panics when Filename is blank too, since lumberjack would then write into os.TempDir()
//
// NewZapLumberjack 创建新的 ZapLumberjack 实例
// level 不是 zap 的级别时 panic，见 zaplogs.ValidateLevel
// Filename 是空串时同样 panic，否则 lumberjack 会写进系统的临时目录
func NewZapLumberjack(rotatingFile *lumberjack.Logger, level zapcore.Level) *ZapLumberjack {
	if rotatingFile.Filename == "" {
		panic(errors.New("new zap lumberjack is wrong: no Filename given"))
	}
	if err := zaplogs.ValidateLevel(level); err != nil {
		panic(errors.WithMessage(err, "new zap lumberjack is wrong"))
	}
	return &ZapLumberjack{
		Logger: rotatingFile,
		Level:  level,
	}
}

// Close closes the lumberjack log instance
// Repeated invocations are safe; subsequent invocations do nothing
//
// Close 关闭 lumberjack 日志实例
// 可以安全多次调用，后续调用不会有任何效果
func (cfg *ZapLumberjack) Close() error {
	if err := cfg.Logger.Close(); err != nil {
		return errors.WithMessage(err, "close lumberjack is wrong")
	}
	return nil
}

// LoggerConfig holds the outputs of one log and the settings the outputs share
// LoggerConfig 保存一个日志的全部输出目标，以及这些输出共用的设置
type LoggerConfig struct {
	Outputs  []*ZapLumberjack // Output destinations, each with its own file and log threshold // 输出目标，各自有自己的文件和级别
	Encoding zaplogs.Encoding // zaplogs.EncodingConsole, zaplogs.EncodingJSON, decides how each line looks // zaplogs.EncodingConsole 或 zaplogs.EncodingJSON，决定每行日志长什么样
	Debug    bool             // true: stack trace from WARN, and DPanic panics; false: stack trace from ERROR // true：从 WARN 起附调用栈，DPanic 会 panic；false：从 ERROR 起附调用栈
	Skip     int              // Stack skip depth, 0 in most cases // 调用栈跳过深度，通常是 0
}

// NewLoggerConfig creates a LoggerConfig with console encoding and debug mode on
// Set Encoding to zaplogs.EncodingJSON when a log pipeline reads the files
//
// NewLoggerConfig 创建控制台格式、开启调试模式的 LoggerConfig
// 日志文件交给日志采集系统读时，把 Encoding 设成 zaplogs.EncodingJSON
func NewLoggerConfig(outputs ...*ZapLumberjack) *LoggerConfig {
	return &LoggerConfig{
		Outputs:  outputs,
		Encoding: zaplogs.EncodingConsole,
		Debug:    true,
		Skip:     0,
	}
}

// WithEncoding sets the encoding, zaplogs.EncodingConsole and zaplogs.EncodingJSON, see LoggerConfig.Encoding
// WithEncoding 设置编码，zaplogs.EncodingConsole 或 zaplogs.EncodingJSON，见 LoggerConfig.Encoding
func (c *LoggerConfig) WithEncoding(encoding zaplogs.Encoding) *LoggerConfig {
	c.Encoding = encoding
	return c
}

// WithDebug sets the debug mode, see LoggerConfig.Debug
// WithDebug 设置调试模式，见 LoggerConfig.Debug
func (c *LoggerConfig) WithDebug(debug bool) *LoggerConfig {
	c.Debug = debug
	return c
}

// WithSkip sets the stack skip depth
// WithSkip 设置调用栈跳过深度
func (c *LoggerConfig) WithSkip(skip int) *LoggerConfig {
	c.Skip = skip
	return c
}

// GetLogger creates a log that outputs to multiple destinations with various levels
// Supports auto log rotation when file exceeds size limit
// Also supports stdout and stderr as output destinations
// Writes console lines with debug mode on, the same as NewLogger(NewLoggerConfig(configs...))
//
// GetLogger 创建输出到多个不同级别目标的日志实例
// 支持文件超过大小限制时自动轮转
// 同时支持 stdout 和 stderr 作为输出目标
// 写控制台格式并开启调试模式，等同于 NewLogger(NewLoggerConfig(configs...))
func GetLogger(configs []*ZapLumberjack) *zap.Logger {
	return NewLogger(NewLoggerConfig(configs...))
}

// NewLogger creates a log from LoggerConfig
// Panics when Outputs is blank, when Encoding is not one zaplog takes, and when Skip is negative
//
// NewLogger 根据 LoggerConfig 创建日志实例
// 没有 Outputs、Encoding 不是 zaplog 接受的取值、Skip 为负数时 panic
func NewLogger(cfg *LoggerConfig) *zap.Logger {
	if len(cfg.Outputs) == 0 {
		panic(errors.New("no outputs given, need at least one"))
	}
	tee := NewZapTee(cfg.Outputs, zaplogs.NewEncoder(cfg.Encoding))
	options := zaplogs.NewLoggerOptionsWithSkip(cfg.Debug, cfg.Skip)
	zapLog := zap.New(tee, options...)
	return zapLog
}

// NewZapTee creates a Tee Core that outputs to multiple lumberjack logs
// Combines outputs with distinct log thresholds and file rotation across multiple destinations
//
// NewZapTee 创建输出到多个 lumberjack 日志实例的 Tee Core
// 组合多个输出目标，各自按日志级别过滤并支持文件轮转
func NewZapTee(configs []*ZapLumberjack, encoder zapcore.Encoder) zapcore.Core {
	cores := make([]zapcore.Core, 0)
	for _, cfg := range configs {
		switch cfg.Logger.Filename {
		case "stdout":
			cores = append(cores, zapcore.NewCore(encoder, zapcore.Lock(os.Stdout), cfg.Level))
		case "stderr":
			cores = append(cores, zapcore.NewCore(encoder, zapcore.Lock(os.Stderr), cfg.Level))
		default:
			cores = append(cores, zapcore.NewCore(encoder, zapcore.AddSync(cfg.Logger), cfg.Level))
		}
	}
	tee := zapcore.NewTee(cores...)
	return tee
}
