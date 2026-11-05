package main

import (
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func main() {
	// Build a log from Config, then swap the package-wide logs in one line
	// 用 Config 创建日志，再一行替换包级日志
	cfg := zaplog.NewConfig().WithLevel(zapcore.InfoLevel)
	zaplog.SetLog(zaplog.MustNewLog(cfg).With(zap.String("service", "demo")))

	zaplog.LOG.Debug("not printed, below INFO")
	zaplog.LOG.Info("abc", zap.String("xyz", "uvw"))
	zaplog.SUG.Infof("abc xyz=%v", "uvw")
}
