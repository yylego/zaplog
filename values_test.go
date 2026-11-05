package zaplog

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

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
