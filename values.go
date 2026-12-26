// Package zaplog: Flexible high-performance logging package built on uber-go/zap
// Provides package-wide instances, configuration management, and stack skip tools
// Supports both structured logging (LOG) and sugared logging (SUG) interfaces
//
// zaplog: 基于 uber-go/zap 构建的灵活高性能日志包
// 提供包级日志实例、配置管理和调用栈跳过工具
// 同时支持结构化日志 (LOG) 和简化日志 (SUG) 接口
package zaplog

import (
	"log"
	"log/slog"

	"go.uber.org/zap"
	"go.uber.org/zap/exp/zapslog"
)

// LOGGER is the package-wide Zap instance with default configuration
// LOGGER 是使用默认配置的包级 Zap 实例
var LOGGER = MustNewZap(NewConfig())

// ZAP is an alias of LOGGER
// ZAP 是 LOGGER 的别名
var ZAP = LOGGER

// LOG is the most common structured log instance
// LOG 是最常用的结构化日志实例
var LOG = LOGGER.LOG

// SUG is the sugared log instance with concise API
// SUG 是具有简化 API 的 sugared 日志实例
var SUG = LOGGER.SUG

// LOGS provides pre-configured logs with various skip depths
// LOGS 提供预配置的不同跳过深度的日志实例
var LOGS = NewSkipLogs(LOG)

// ZAPS provides pre-configured Zap instances with various skip depths
// ZAPS 提供预配置的不同跳过深度的 Zap 实例
var ZAPS = NewSkipZaps(LOG)

// SetLog replaces package-wide log variables with custom zap.Logger instance
// Use this function when default log format does not meet the needs
// Package-wide variables let packages define a log format and use it throughout the process
// Use at system startup, not during business logic execution
// Unit tests show how to reset custom log printing
// Use ReplaceGlobals to also route zap.L() and slog.Default() to this log
//
// SetLog 用自定义 zap.Logger 实例替换包级日志变量
// 当默认日志格式不满足需求时使用此函数
// 包级变量让日志使用更方便，其它包可以定义日志格式直接使用
// 推荐在系统启动时调用，而不要在业务逻辑执行期间调用
// 单元测试代码演示了如何重置自定义日志打印
// 要让 zap.L()、slog.Default() 也走同一个日志，请用 ReplaceGlobals
func SetLog(zapLog *zap.Logger) {
	LOGGER = NewZap(zapLog)
	ZAP = LOGGER
	LOG = LOGGER.LOG // The functions below use this instance to construct new objects // 下面的函数依赖于此变量，它们会重新构造新对象
	SUG = LOGGER.SUG

	LOGS = NewSkipLogs(zapLog)
	ZAPS = NewSkipZaps(zapLog)
}

// ReplaceGlobals routes this package, zap.L() and slog.Default() to zapLog and returns a restore function.
// Run it at startup, before deriving sub logs; instances derived from zap.L() and slog.Default() before it runs keep the old log.
// slog.SetDefault also routes the standard log package's output to this log; restore undoes that change too.
// Logs made through slog include a stack trace from ERROR, even when zapLog has one from WARN.
//
// ReplaceGlobals 让包级日志、zap.L() 和 slog.Default() 共用 zapLog，返回恢复函数。
// 应在启动时、派生子日志前安装；此前从 zap.L() 或 slog.Default() 派生的实例不会迁移。
// slog.SetDefault 还会让标准库 log 包的输出走这个日志，恢复函数也会还原这项变化。
// 通过 slog 打的日志从 ERROR 起附调用栈，即使 zapLog 设成从 WARN 起附。
func ReplaceGlobals(zapLog *zap.Logger) func() {
	previousZap, previousAlias := LOGGER, ZAP
	previousLog, previousSug := LOG, SUG
	previousLogs, previousZaps := LOGS, ZAPS
	previousSlog := slog.Default()
	previousOutput, previousFlags := log.Writer(), log.Flags()
	SetLog(zapLog)
	restoreZap := zap.ReplaceGlobals(zapLog)
	slog.SetDefault(slog.New(zapslog.NewHandler(zapLog.Core(), zapslog.WithCaller(true), zapslog.WithName(zapLog.Name()))))
	return func() {
		LOGGER, ZAP = previousZap, previousAlias
		LOG, SUG = previousLog, previousSug
		LOGS, ZAPS = previousLogs, previousZaps
		restoreZap()
		slog.SetDefault(previousSlog)
		log.SetOutput(previousOutput)
		log.SetFlags(previousFlags)
	}
}
