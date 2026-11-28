package main

import (
	"log/slog"
	"os"

	"github.com/yylego/zaplog"
	"github.com/yylego/zaplog/zaplumberjack"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func main() {
	newestPath := "log-newest.log"
	oldestPath := "log-oldest.log"
	// Keep past logs in log-oldest.log; log-newest.log starts fresh on each run.
	// log-oldest.log 保留历史日志，log-newest.log 每次运行重新开始。
	if err := os.Truncate(newestPath, 0); err != nil && !os.IsNotExist(err) {
		panic(err)
	}
	var outputs []*zaplumberjack.ZapLumberjack
	for _, path := range []string{"stdout", newestPath, oldestPath} {
		output := zaplumberjack.NewZapLumberjackFromConfig(zaplumberjack.NewConfig(path, zapcore.DebugLevel))
		outputs = append(outputs, output)
		defer func() {
			if err := output.Close(); err != nil {
				panic(err)
			}
		}()
	}
	restore := zaplog.ReplaceGlobals(zaplumberjack.GetLogger(outputs))
	defer restore()

	zaplog.LOG.Info("zaplog route", zap.String("source", "zaplog"))
	zap.L().Info("zap route", zap.String("source", "zap"))
	slog.Info("slog route", slog.String("source", "slog"))
}
