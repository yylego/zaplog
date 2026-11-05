package main

import (
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
)

func main() {
	// The log reports this line
	// 日志报告的是这一行
	zaplog.LOG.Info("direct log", zap.String("xyz", "uvw"))

	// The log reports this line too, not the line inside logStep
	// 日志报告的也是这一行，而不是 logStep 里面的那一行
	logStep("step one")
}

// logStep is a wrapping function that logs on behalf of the code that calls it
// Skip1 skips logStep itself, so the log points at the line that calls logStep
//
// logStep 是替调用方打日志的封装函数
// Skip1 跳过 logStep 自己这一层，日志就指向调用 logStep 的那一行
func logStep(step string) {
	zaplog.LOGS.Skip1.Info("step done", zap.String("step", step))
}
