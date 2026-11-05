package zaplog_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// TestZap_SubLog checks the sub log adds its fields to each log
// TestZap_SubLog 检查子日志把字段加到每条日志里
func TestZap_SubLog(t *testing.T) {
	zp, logs := newObservedZap()
	sub := zp.SubLog(zap.String("module", "abc"), zap.String("K", "V"))
	sub.Debug("msg", zap.Int("a", 1))

	entries := logs.TakeAll()
	require.Len(t, entries, 1)
	require.Equal(t, map[string]any{"module": "abc", "K": "V", "a": int64(1)}, entries[0].ContextMap())
}

// TestZap_NewLog checks NewLog adds k and v as a string field, plus the extra fields
// TestZap_NewLog 检查 NewLog 把键值作为字符串字段加上，另外的字段也一起加上
func TestZap_NewLog(t *testing.T) {
	zp, logs := newObservedZap()
	sub := zp.NewLog("module", "abc", zap.String("K", "V"))
	sub.Debug("msg")

	entries := logs.TakeAll()
	require.Len(t, entries, 1)
	require.Equal(t, map[string]any{"module": "abc", "K": "V"}, entries[0].ContextMap())
}

// TestZap_SubZap checks the sub Zap adds its fields to each log, both LOG and SUG
// TestZap_SubZap 检查子 Zap 把字段加到每条日志里，LOG 和 SUG 都一样
func TestZap_SubZap(t *testing.T) {
	zp, logs := newObservedZap()
	sub := zp.SubZap(zap.String("module", "abc"), zap.String("K", "V"))
	sub.LOG.Debug("msg", zap.Int("a", 1))
	sub.SUG.Debugw("msg", "b", 2)

	entries := logs.TakeAll()
	require.Len(t, entries, 2)
	require.Equal(t, map[string]any{"module": "abc", "K": "V", "a": int64(1)}, entries[0].ContextMap())
	require.Equal(t, map[string]any{"module": "abc", "K": "V", "b": int64(2)}, entries[1].ContextMap())
}

// TestZap_NewZap checks NewZap adds k and v as a string field, plus the extra fields
// TestZap_NewZap 检查 NewZap 把键值作为字符串字段加上，另外的字段也一起加上
func TestZap_NewZap(t *testing.T) {
	zp, logs := newObservedZap()
	sub := zp.NewZap("module", "abc", zap.String("K", "V"))
	sub.LOG.Debug("msg")

	entries := logs.TakeAll()
	require.Len(t, entries, 1)
	require.Equal(t, map[string]any{"module": "abc", "K": "V"}, entries[0].ContextMap())
}

// TestZap_SkipLog checks a log made inside a wrapping function with SkipLog(1) reports the code that calls that function
// TestZap_SkipLog 检查在辅助函数里用 SkipLog(1) 打的日志，报告的是调用这个辅助函数的代码
func TestZap_SkipLog(t *testing.T) {
	zp, logs := newObservedZap()
	logStep := func() {
		zp.SkipLog(1, zap.Int("c", 3)).Debug("abc")
	}
	logStep()

	entries := logs.TakeAll()
	require.Len(t, entries, 1)
	require.Equal(t, "github.com/yylego/zaplog_test.TestZap_SkipLog", entries[0].Caller.Function)
	require.Equal(t, map[string]any{"c": int64(3)}, entries[0].ContextMap())
}

// TestZap_SkipZap checks SkipZap(1) works the same as SkipLog(1), LOG and SUG alike
// TestZap_SkipZap 检查 SkipZap(1) 跟 SkipLog(1) 效果一样，LOG 和 SUG 都一样
func TestZap_SkipZap(t *testing.T) {
	zp, logs := newObservedZap()
	logStep := func() {
		sub := zp.SkipZap(1, zap.Int("c", 3))
		sub.LOG.Debug("abc")
		sub.SUG.Debug("xyz")
	}
	logStep()

	entries := logs.TakeAll()
	require.Len(t, entries, 2)
	for _, item := range entries {
		require.Equal(t, "github.com/yylego/zaplog_test.TestZap_SkipZap", item.Caller.Function)
		require.Equal(t, map[string]any{"c": int64(3)}, item.ContextMap())
	}
}
