package zaplog

import (
	"log"
	"log/slog"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

// TestReplaceGlobals_Routes checks that zaplog.LOG, zap.L() and slog.Default() write to the same core.
// TestReplaceGlobals_Routes 检查三个日志入口的消息完整汇合。
func TestReplaceGlobals_Routes(t *testing.T) {
	core, logs := observer.New(zapcore.InfoLevel)
	t.Cleanup(ReplaceGlobals(zap.New(core)))
	LOG.Info("zaplog route")
	zap.L().Info("zap route")
	_, file, line, ok := runtime.Caller(0)
	slog.Default().Info("slog route")
	require.True(t, ok)
	entries := logs.All()
	require.Len(t, entries, 3)
	require.Equal(t, file, entries[2].Caller.File)
	require.Equal(t, line+1, entries[2].Caller.Line)
	var messages []string
	for _, item := range logs.All() {
		messages = append(messages, item.Message)
	}
	require.Equal(t, []string{"zaplog route", "zap route", "slog route"}, messages)
}

// TestReplaceGlobals_Restore checks the package values, zap.L(), slog.Default() and the standard log output come back once restore runs.
// TestReplaceGlobals_Restore 检查各个全局值和标准日志输出恢复原状。
func TestReplaceGlobals_Restore(t *testing.T) {
	previousZap, previousSlog := zap.L(), slog.Default()
	previousOutput, previousFlags := log.Writer(), log.Flags()
	previousInstance, previousAlias := LOGGER, ZAP
	previousLog, previousSug, previousLogs, previousZaps := LOG, SUG, LOGS, ZAPS
	core, logs := observer.New(zapcore.InfoLevel)
	restore := ReplaceGlobals(zap.New(core))
	t.Cleanup(restore)
	log.Print("standard log route")
	entries := logs.All()
	require.Len(t, entries, 1)
	require.Equal(t, "standard log route", entries[0].Message)
	restore()
	require.Same(t, previousZap, zap.L())
	require.Same(t, previousSlog, slog.Default())
	require.Same(t, previousOutput, log.Writer())
	require.Equal(t, previousFlags, log.Flags())
	require.Same(t, previousInstance, LOGGER)
	require.Same(t, previousAlias, ZAP)
	require.Same(t, previousLog, LOG)
	require.Same(t, previousSug, SUG)
	require.Same(t, previousLogs, LOGS)
	require.Same(t, previousZaps, ZAPS)
}

// TestValues checks the package-wide variables point at the same log, so each name gives the same output
// TestValues 检查各个包级变量指向同一个日志，用哪个名字打日志效果都一样
func TestValues(t *testing.T) {
	require.Same(t, LOGGER, ZAP)
	require.Same(t, LOGGER.LOG, LOG)
	require.Same(t, LOGGER.SUG, SUG)
}

// TestSetLog checks SetLog swaps each package-wide log, LOGS and ZAPS included
// TestSetLog 检查 SetLog 替换了每个包级日志，包括 LOGS 和 ZAPS
func TestSetLog(t *testing.T) {
	previous := LOG
	t.Cleanup(func() { SetLog(previous) })

	core, logs := observer.New(zapcore.DebugLevel)
	SetLog(zap.New(core))
	require.Same(t, LOGGER, ZAP)
	require.Same(t, LOGGER.LOG, LOG)
	require.Same(t, LOGGER.SUG, SUG)

	LOG.Info("a")
	SUG.Info("b")
	LOGS.Skip0.Info("c")
	ZAPS.Skip0.LOG.Info("d")

	var messages []string
	for _, item := range logs.TakeAll() {
		messages = append(messages, item.Message)
	}
	require.Equal(t, []string{"a", "b", "c", "d"}, messages)
}
