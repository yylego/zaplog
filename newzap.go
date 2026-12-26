package zaplog

import (
	"io/fs"
	"os"

	"github.com/pkg/errors"
	"go.uber.org/multierr"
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
	return NewZap(MustNewLog(cfg))
}

// Close flushes the buffered log entries, and returns the cause when that fails
// Failures on the standard streams are left out: terminals and pipes do not support sync, and the lines are written there at once
//
// Close 刷新所有缓冲的日志条目，失败时返回错误
// stdout 和 stderr 上的失败不算：终端和管道不支持 sync，日志在写的时候就已经送出去
func (T *Zap) Close() error {
	var causes []error
	for _, cause := range multierr.Errors(T.LOG.Sync()) {
		var pathCause *fs.PathError
		if errors.As(cause, &pathCause) && (pathCause.Path == os.Stdout.Name() || pathCause.Path == os.Stderr.Name()) {
			continue
		}
		causes = append(causes, cause)
	}
	return multierr.Combine(causes...)
}
