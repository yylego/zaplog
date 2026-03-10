package zaplog

import (
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

// Zap wraps zap.Logger and zap.SugaredLogger in one instance
// Provides both structured and sugared logging interfaces
//
// Zap 将 zap.Logger 和 zap.SugaredLogger 封装在一个实例中
// 同时提供结构化和简化的日志接口
type Zap struct {
	LOG *zap.Logger        // Structured log with type-safe fields // 带有类型安全字段的结构化日志
	SUG *zap.SugaredLogger // Sugared log with concise API // 简化 API 的 sugared 日志
}

// NewZap creates a new Zap instance from zap.Logger
// Auto creates SugaredLogger from the given log instance
//
// NewZap 从 zap.Logger 创建新的 Zap 实例
// 自动从给定的日志实例创建 SugaredLogger
func NewZap(zapLog *zap.Logger) *Zap {
	return &Zap{
		LOG: zapLog,
		SUG: zapLog.Sugar(),
	}
}

// NewZapSkip creates a new Zap instance with adjusted skip depth
// Helps when wrapping log in functions
//
// NewZapSkip 创建带有调整跳过深度的新 Zap 实例
// 在函数中封装日志时很有用
func NewZapSkip(zapLog *zap.Logger, skipDepth int) *Zap {
	return NewZap(zapLog.WithOptions(zap.AddCallerSkip(skipDepth)))
}

// MustNewZap creates a new Zap instance from Config, panics on error
// Use when log creation must succeed
//
// MustNewZap 从 Config 创建新的 Zap 实例，出错时 panic
// 在日志实例创建必须成功时使用
func MustNewZap(cfg *Config) *Zap {
	zapLog, err := NewZapLog(cfg)
	if err != nil {
		panic(errors.Wrap(err, "ERROR WHEN NEW ZAP LOG"))
	}
	return NewZap(zapLog)
}

// Close flushes any buffered log entries
// Returns error if sync fails
//
// Close 刷新所有缓冲的日志条目
// 如果同步失败则返回错误
func (T *Zap) Close() error {
	return T.LOG.Sync()
}
