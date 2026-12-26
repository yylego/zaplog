package zaplog

import (
	"github.com/pkg/errors"
	"github.com/yylego/zaplog/internal/utils"
	"github.com/yylego/zaplog/zaplogs"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Config represents the configuration options when creating zap log
// Encoding decides how each line looks, Debug switches development mode, the two are separate
//
// Config 表示创建 zap 日志时的配置选项
// Encoding 决定每行日志长什么样，Debug 决定开发模式的行为，两者互不影响
type Config struct {
	Encoding    zaplogs.Encoding // zaplogs.EncodingConsole (tab-separated text), zaplogs.EncodingJSON (one JSON object each line) // zaplogs.EncodingConsole（Tab 分隔的文本）或 zaplogs.EncodingJSON（每行一个 JSON 对象）
	Debug       bool             // true: stack trace from WARN, and DPanic panics; false: stack trace from ERROR // true：从 WARN 起附调用栈，DPanic 会 panic；false：从 ERROR 起附调用栈
	Level       zapcore.Level    // zap's own level type: zapcore.DebugLevel, zapcore.InfoLevel and so on // zap 自己的级别类型：zapcore.DebugLevel、zapcore.InfoLevel 等
	OutputPaths []string         // Output destinations (stdout, file paths) // 输出目标 (stdout, 文件路径)
	Skip        int              // Skip depth in stack trace // 调用栈跟踪中的跳过深度
}

// NewConfig creates a new Config with default development settings
// Returns config with console encoding, debug mode enabled, a DEBUG threshold, and stdout output
//
// NewConfig 使用默认开发设置创建新的 Config
// 返回控制台格式、启用调试模式、DEBUG 级别和 stdout 输出的配置
func NewConfig() *Config {
	return &Config{
		Encoding:    zaplogs.EncodingConsole,
		Debug:       true,
		Level:       zapcore.DebugLevel,
		OutputPaths: []string{"stdout"},
		Skip:        0,
	}
}

// WithEncoding sets the encoding, zaplogs.EncodingConsole and zaplogs.EncodingJSON, see Config.Encoding
// WithEncoding 设置编码，zaplogs.EncodingConsole 或 zaplogs.EncodingJSON，见 Config.Encoding
func (c *Config) WithEncoding(encoding zaplogs.Encoding) *Config {
	c.Encoding = encoding
	return c
}

// WithDebug sets the debug mode, see Config.Debug
// WithDebug 设置调试模式，见 Config.Debug
func (c *Config) WithDebug(debug bool) *Config {
	c.Debug = debug
	return c
}

// WithLevel sets the log threshold, such as zapcore.InfoLevel
// WithLevel 设置日志级别，例如 zapcore.InfoLevel
func (c *Config) WithLevel(level zapcore.Level) *Config {
	c.Level = level
	return c
}

// WithSkip sets the stack skip depth
// WithSkip 设置调用栈跳过深度
func (c *Config) WithSkip(skip int) *Config {
	c.Skip = skip
	return c
}

// SetOutputPaths replaces the output paths, repeats removed
// A blank list does not pass Validate, since the log would go nowhere
//
// SetOutputPaths 用新的输出路径替换原有的，并去掉重复的
// 空列表通不过 Validate，因为日志没有地方可写
func (c *Config) SetOutputPaths(paths []string) *Config {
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

// Validate returns an error when Encoding, Level is not one zaplog takes, when OutputPaths is blank, and when Skip is negative
// Each Encoding and Level value compiles, but just a part of them make sense here, see zaplogs.Encoding and zaplogs.ValidateLevel
//
// Validate 在 Encoding 或 Level 不是 zaplog 接受的取值、没有 OutputPaths、Skip 为负数时返回错误
// Encoding 和 Level 的任何值都能编译，但只有一部分在这里有意义，见 zaplogs.Encoding 和 zaplogs.ValidateLevel
func (c *Config) Validate() error {
	if err := c.Encoding.Validate(); err != nil {
		return errors.WithMessage(err, "invalid Encoding value")
	}
	if err := zaplogs.ValidateLevel(c.Level); err != nil {
		return errors.WithMessage(err, "invalid Level value")
	}
	if len(c.OutputPaths) == 0 {
		return errors.New("no OutputPaths given, need at least one")
	}
	if c.Skip < 0 {
		return errors.Errorf("invalid Skip value: %d is negative", c.Skip)
	}
	return nil
}

// NewZapLog creates a new zap.Logger from Config settings
// Returns error if the config fails Validate, and when log creation fails
//
// NewZapLog 根据 Config 设置创建新的 zap.Logger
// 配置通不过 Validate 或日志实例创建失败时返回错误
func NewZapLog(cfg *Config) (*zap.Logger, error) {
	if err := cfg.Validate(); err != nil {
		return nil, errors.WithMessage(err, "new zap log is wrong")
	}
	config := NewZapConfig(cfg)

	zapLog, err := config.Build(zap.AddCallerSkip(cfg.Skip))
	if err != nil {
		return nil, errors.Wrap(err, "new zap log is wrong")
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
		panic(errors.WithMessage(err, "must new log"))
	}
	return zapLog
}

// NewZapConfig creates zap.Config from Config, Skip goes into the build options in NewZapLog
// Encoding decides how each line looks, see zaplogs.NewEncoderConfig
// Debug picks zap's development config (stack trace from WARN, DPanic panics), else the production config
// Sampling is off in both, so no log gets dropped
// Panics when the config fails Validate, NewZapLog returns that as an error in place
//
// NewZapConfig 根据 Config 创建 zap.Config，Skip 由 NewZapLog 作为构建选项设置
// Encoding 决定每行日志长什么样，见 zaplogs.NewEncoderConfig
// Debug 选 zap 的开发配置（从 WARN 起附调用栈、DPanic 会 panic），否则选生产配置
// 两种都关掉采样，不丢任何一条日志
// 配置通不过 Validate 时 panic，NewZapLog 则把它作为错误返回
func NewZapConfig(cfg *Config) *zap.Config {
	if err := cfg.Validate(); err != nil {
		panic(errors.WithMessage(err, "new zap config is wrong"))
	}
	var config *zap.Config
	if cfg.Debug {
		config = utils.GetValuePointer(zap.NewDevelopmentConfig())
	} else {
		config = utils.GetValuePointer(zap.NewProductionConfig())
	}
	config.Sampling = nil // Keep each log, zap's production config would drop repeats past 100 each second // 每条日志都保留，zap 的生产配置会丢掉每秒超过 100 条的重复日志
	config.Encoding = string(cfg.Encoding)
	config.EncoderConfig = zaplogs.NewEncoderConfig(cfg.Encoding)
	config.OutputPaths = cfg.OutputPaths
	config.Level = zap.NewAtomicLevelAt(cfg.Level)
	return config
}
