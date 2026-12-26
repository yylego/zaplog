package zaplog

import (
	"sync"

	"go.uber.org/zap"
)

// SkipLogs provides pre-configured logs with various skip depths
// Contains common skip depths (0-4) and caches on-demand created ones
//
// SkipLogs 提供预配置的不同跳过深度的日志实例
// 包含常用的跳过深度 (0-4) 并缓存按需创建的实例
type SkipLogs struct {
	amino *zap.Logger // Base log instance // 基础日志实例
	Skip0 *zap.Logger // No stack skip // 无调用栈跳过
	Skip1 *zap.Logger // Skip 1 stack frame // 跳过 1 层调用栈
	Skip2 *zap.Logger // Skip 2 stack frames // 跳过 2 层调用栈
	Skip3 *zap.Logger // Skip 3 stack frames // 跳过 3 层调用栈
	Skip4 *zap.Logger // Skip 4 stack frames // 跳过 4 层调用栈
	cache sync.Map    // skipDepth -> *zap.Logger, on-demand created logs // skipDepth -> *zap.Logger，按需创建的日志实例缓存
}

// NewSkipLogs creates a new SkipLogs instance with pre-configured skip depths
// Initializes Skip0-Skip4 and creates a blank cache
//
// NewSkipLogs 创建带有预配置跳过深度的新 SkipLogs 实例
// 初始化 Skip0-Skip4 并创建空白缓存
func NewSkipLogs(zapLog *zap.Logger) *SkipLogs {
	return &SkipLogs{
		amino: zapLog,
		Skip0: newSkipDepth(zapLog, 0),
		Skip1: newSkipDepth(zapLog, 1),
		Skip2: newSkipDepth(zapLog, 2),
		Skip3: newSkipDepth(zapLog, 3),
		Skip4: newSkipDepth(zapLog, 4),
	}
}

// Skip returns a log with the specified skip depth
// Uses pre-configured instances (0-4); remaining instances are created and cached on demand
// A negative depth takes back frames the base log skips, the same as zap.AddCallerSkip
//
// Skip 返回指定跳过深度的日志实例
// 使用预配置的实例 (0-4) 或按需创建/缓存新实例
// 负数抵消基础日志已经跳过的层数，跟 zap.AddCallerSkip 一样
func (Z *SkipLogs) Skip(skipDepth int) *zap.Logger {
	switch skipDepth {
	case 0:
		return Z.Skip0
	case 1:
		return Z.Skip1
	case 2:
		return Z.Skip2
	case 3:
		return Z.Skip3
	case 4:
		return Z.Skip4
	default:
		if res, ok := Z.cache.Load(skipDepth); ok { // Fast path with no new log // 快速路径，不用新建日志实例
			return res.(*zap.Logger)
		}
		res, _ := Z.cache.LoadOrStore(skipDepth, newSkipDepth(Z.amino, skipDepth)) // The one stored wins // 存进去的那个胜出
		return res.(*zap.Logger)
	}
}

// newSkipDepth creates a log with the specified skip depth
// newSkipDepth 创建指定跳过深度的日志实例
func newSkipDepth(zapLog *zap.Logger, skipDepth int) *zap.Logger {
	return zapLog.WithOptions(zap.AddCallerSkip(skipDepth))
}
