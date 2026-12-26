package zaplog

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

// TestNewSkipZaps checks a Zap made inside a wrapping function with Skip1 reports the code that calls that function, LOG and SUG alike
// TestNewSkipZaps 检查在辅助函数里用 Skip1 打的日志，LOG 和 SUG 报告的都是调用这个辅助函数的代码
func TestNewSkipZaps(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	skipZaps := NewSkipZaps(zap.New(core, zap.AddCaller()))
	logStep := func() {
		skipZaps.Skip1.LOG.Debug("abc")
		skipZaps.Skip1.SUG.Debug("xyz")
	}
	logStep()

	entries := logs.TakeAll()
	require.Len(t, entries, 2)
	for _, item := range entries {
		require.Equal(t, "github.com/yylego/zaplog.TestNewSkipZaps", item.Caller.Function)
	}
}

// TestSkipZaps_Skip checks Skip(0) to Skip(4) give the prebuilt ones
// TestSkipZaps_Skip 检查 Skip(0) 到 Skip(4) 返回预先建好的实例
func TestSkipZaps_Skip(t *testing.T) {
	skipZaps := NewSkipZaps(zap.NewNop())
	require.Same(t, skipZaps.Skip0, skipZaps.Skip(0))
	require.Same(t, skipZaps.Skip1, skipZaps.Skip(1))
	require.Same(t, skipZaps.Skip2, skipZaps.Skip(2))
	require.Same(t, skipZaps.Skip3, skipZaps.Skip(3))
	require.Same(t, skipZaps.Skip4, skipZaps.Skip(4))
}

// TestSkipZaps_Negative checks Skip(-1) takes back the one frame the base log skips, LOG and SUG alike
// TestSkipZaps_Negative 检查 Skip(-1) 抵消基础日志已经跳过的一层，LOG 和 SUG 都一样
func TestSkipZaps_Negative(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	skipZaps := NewSkipZaps(zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1)))
	skipZaps.Skip(-1).LOG.Debug("abc")
	skipZaps.Skip(-1).SUG.Debug("xyz")

	entries := logs.TakeAll()
	require.Len(t, entries, 2)
	for _, item := range entries {
		require.Equal(t, "github.com/yylego/zaplog.TestSkipZaps_Negative", item.Caller.Function)
	}
}

// TestSkipZaps_SkipCache checks a depth past 4 is built once and cached, also when goroutines ask it at once (run with -race)
// TestSkipZaps_SkipCache 检查大于 4 的深度只创建一次并被缓存，多个协程同时取也一样（用 -race 运行）
func TestSkipZaps_SkipCache(t *testing.T) {
	skipZaps := NewSkipZaps(zap.NewNop())
	require.Same(t, skipZaps.Skip(7), skipZaps.Skip(7))

	results := make([]*Zap, 10)
	var wg sync.WaitGroup
	for idx := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[idx] = skipZaps.Skip(9)
		}()
	}
	wg.Wait()
	for _, res := range results {
		require.Same(t, results[0], res)
	}
}
