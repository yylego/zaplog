package zaplog

import (
	"github.com/pkg/errors"
	"github.com/yylego/zaplog/internal/utils"
	"github.com/yylego/zaplog/zaplogs"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Config represents the configuration options when creating zap log
// Contains debug mode, log level, output paths, and skip settings
//
// Config 表示创建 zap 日志时的配置选项
// 包含调试模式、日志级别、输出路径和跳过设置
type Config struct {
	Debug       bool     // Enable development mode with detailed output // 启用开发模式，带有详细输出
	Level       string   // Log level (DEBUG, INFO, WARN, ERROR) // 日志级别 (DEBUG, INFO, WARN, ERROR)
	OutputPaths []string // Output destinations (stdout, file paths) // 输出目标 (stdout, 文件路径)
	Skip        int      // Skip depth in stack trace // 调用栈跟踪中的跳过深度
}

// NewConfig creates a new Config with default development settings
// Returns config with debug mode enabled, DEBUG level, and stdout output
//
// NewConfig 使用默认开发设置创建新的 Config
// 返回启用调试模式、DEBUG 级别和 stdout 输出的配置
func NewConfig() *Config {
	return &Config{
		Debug:       true,
		Level:       "DEBUG",
		OutputPaths: []string{"stdout"},
		Skip:        0,
	}
}

// SetOutputPaths sets the output paths, defaults to stdout when not specified
// Returns the Config instance to support method chaining
//
// SetOutputPaths 设置输出路径，未指定时默认使用 stdout
// 返回 Config 实例以支持方法链式调用
func (c *Config) SetOutputPaths(paths []string) *Config {
	if len(paths) == 0 {
		paths = []string{"stdout"}
	}
	c.OutputPaths = utils.RemoveDuplicate(paths)
	return c
}

// AddOutputPaths appends extra output paths to existing configuration
// Auto removes duplicate paths
//
// AddOutputPaths 向现有配置追加额外的输出路径
// 自动移除重复路径
func (c *Config) AddOutputPaths(paths ...string) *Config {
	c.OutputPaths = utils.RemoveDuplicate(append(c.OutputPaths, paths...))
	return c
}

// NewZapLog creates a new zap.Logger from Config settings
// Returns error if log creation fails
//
// NewZapLog 根据 Config 设置创建新的 zap.Logger
// 如果日志实例创建失败则返回错误
func NewZapLog(cfg *Config) (*zap.Logger, error) {
	config := NewZapConfig(cfg.Debug, cfg.Level, cfg.OutputPaths)

	var opts []zap.Option
	if cfg.Skip > 0 {
		opts = append(opts, zap.AddCallerSkip(cfg.Skip))
	}

	zapLog, err := config.Build(opts...)
	if err != nil {
		return nil, errors.WithMessage(err, "new zap log is wrong")
	}
	return zapLog, nil
}

// MustNewLog creates a new zap.Logger from Config, panics on error
// Pairs with SetLog to swap the package-wide logs in one line: zaplog.SetLog(zaplog.MustNewLog(cfg))
//
// MustNewLog 从 Config 创建新的 zap.Logger，出错时 panic
// 配合 SetLog 一行替换包级日志：zaplog.SetLog(zaplog.MustNewLog(cfg))
func MustNewLog(cfg *Config) *zap.Logger {
	zapLog, err := NewZapLog(cfg)
	if err != nil {
		panic(errors.Wrap(err, "ERROR WHEN NEW ZAP LOG"))
	}
	return zapLog
}

// NewZapConfig creates zap.Config based on debug mode, level and output paths
// Development mode uses trimmed path encoding, production uses short encoding
//
// NewZapConfig 根据调试模式、级别和输出路径创建 zap.Config
// 开发模式使用裁剪路径编码，生产模式使用短编码
func NewZapConfig(debug bool, level string, outputPaths []string) *zap.Config {
	var config *zap.Config
	if debug {
		config = utils.GetValuePointer(zap.NewDevelopmentConfig())
		config.EncoderConfig.EncodeCaller = zaplogs.NewCallerEncoderTrimPath() // Trimmed path in debug // debug 用裁剪路径
	} else {
		config = utils.GetValuePointer(zap.NewProductionConfig())
		config.EncoderConfig.EncodeCaller = zapcore.ShortCallerEncoder // Short path in production // 生产用短路径
	}
	if len(outputPaths) > 0 {
		config.OutputPaths = outputPaths
	}
	config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	config.EncoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	config.Level = zap.NewAtomicLevelAt(zaplogs.ParseLevel(level))
	return config
}
