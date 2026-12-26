package zaplog

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

// TestSkipLogs_Skip checks Skip(0) to Skip(4) give the prebuilt ones
// TestSkipLogs_Skip 检查 Skip(0) 到 Skip(4) 返回预先建好的实例
func TestSkipLogs_Skip(t *testing.T) {
	skipLogs := NewSkipLogs(zap.NewNop())
	require.Same(t, skipLogs.Skip0, skipLogs.Skip(0))
	require.Same(t, skipLogs.Skip1, skipLogs.Skip(1))
	require.Same(t, skipLogs.Skip2, skipLogs.Skip(2))
	require.Same(t, skipLogs.Skip3, skipLogs.Skip(3))
	require.Same(t, skipLogs.Skip4, skipLogs.Skip(4))
}

// TestNewSkipLogs checks a log made inside a wrapping function with Skip1 reports the code that calls that function
// TestNewSkipLogs 检查在辅助函数里用 Skip1 打的日志，报告的是调用这个辅助函数的代码
func TestNewSkipLogs(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	skipLogs := NewSkipLogs(zap.New(core, zap.AddCaller()))
	logStep := func() {
		skipLogs.Skip1.Debug("step done")
	}
	logStep()

	entries := logs.TakeAll()
	require.Len(t, entries, 1)
	require.Equal(t, "github.com/yylego/zaplog.TestNewSkipLogs", entries[0].Caller.Function)
}

// TestSkipLogs_Negative checks Skip(-1) takes back the one frame the base log skips
// TestSkipLogs_Negative 检查 Skip(-1) 抵消基础日志已经跳过的一层
func TestSkipLogs_Negative(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	skipLogs := NewSkipLogs(zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1)))
	skipLogs.Skip(-1).Debug("abc")

	entries := logs.TakeAll()
	require.Len(t, entries, 1)
	require.Equal(t, "github.com/yylego/zaplog.TestSkipLogs_Negative", entries[0].Caller.Function)
}

// TestSkipLogs_SkipCache checks a depth past 4 is built once and cached, also when goroutines ask it at once (run with -race)
// TestSkipLogs_SkipCache 检查大于 4 的深度只创建一次并被缓存，多个协程同时取也一样（用 -race 运行）
func TestSkipLogs_SkipCache(t *testing.T) {
	skipLogs := NewSkipLogs(zap.NewNop())
	require.Same(t, skipLogs.Skip(7), skipLogs.Skip(7))

	results := make([]*zap.Logger, 10)
	var wg sync.WaitGroup
	for idx := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[idx] = skipLogs.Skip(9)
		}()
	}
	wg.Wait()
	for _, res := range results {
		require.Same(t, results[0], res)
	}
}
