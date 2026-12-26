package zaplog

import (
	"sync"

	"go.uber.org/zap"
)

// SkipZaps provides pre-configured Zap instances with various skip depths
// Contains common skip depths (0-4) and caches on-demand created ones
//
// SkipZaps 提供预配置的不同跳过深度的 Zap 实例
// 包含常用的跳过深度 (0-4) 并缓存按需创建的实例
type SkipZaps struct {
	amino *zap.Logger // Base log instance // 基础日志实例
	Skip0 *Zap        // No stack skip // 无调用栈跳过
	Skip1 *Zap        // Skip 1 stack frame // 跳过 1 层调用栈
	Skip2 *Zap        // Skip 2 stack frames // 跳过 2 层调用栈
	Skip3 *Zap        // Skip 3 stack frames // 跳过 3 层调用栈
	Skip4 *Zap        // Skip 4 stack frames // 跳过 4 层调用栈
	cache sync.Map    // skipDepth -> *Zap, on-demand created Zap instances // skipDepth -> *Zap，按需创建的 Zap 实例缓存
}

// NewSkipZaps creates a new SkipZaps instance with pre-configured skip depths
// Initializes Skip0-Skip4 and creates a blank cache
//
// NewSkipZaps 创建带有预配置跳过深度的新 SkipZaps 实例
// 初始化 Skip0-Skip4 并创建空白缓存
func NewSkipZaps(zapLog *zap.Logger) *SkipZaps {
	return &SkipZaps{
		amino: zapLog,
		Skip0: NewZapSkip(zapLog, 0),
		Skip1: NewZapSkip(zapLog, 1),
		Skip2: NewZapSkip(zapLog, 2),
		Skip3: NewZapSkip(zapLog, 3),
		Skip4: NewZapSkip(zapLog, 4),
	}
}

// Skip returns a Zap instance with the specified skip depth
// Uses pre-configured instances (0-4); remaining instances are created and cached on demand
// A negative depth takes back frames the base log skips, the same as zap.AddCallerSkip
//
// Skip 返回指定跳过深度的 Zap 实例
// 使用预配置的实例 (0-4) 或按需创建/缓存新实例
// 负数抵消基础日志已经跳过的层数，跟 zap.AddCallerSkip 一样
func (Z *SkipZaps) Skip(skipDepth int) *Zap {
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
		if res, ok := Z.cache.Load(skipDepth); ok { // Fast path with no new Zap // 快速路径，不用新建 Zap 实例
			return res.(*Zap)
		}
		res, _ := Z.cache.LoadOrStore(skipDepth, NewZapSkip(Z.amino, skipDepth)) // The one stored wins // 存进去的那个胜出
		return res.(*Zap)
	}
}
