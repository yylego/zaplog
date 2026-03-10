// Package zaplog: Flexible high-performance logging package built on uber-go/zap
// Provides package-wide instances, configuration management, and stack skip tools
// Supports both structured logging (LOG) and sugared logging (SUG) interfaces
//
// zaplog: 基于 uber-go/zap 构建的灵活高性能日志包
// 提供包级日志实例、配置管理和调用栈跳过工具
// 同时支持结构化日志 (LOG) 和简化日志 (SUG) 接口
package zaplog

import "go.uber.org/zap"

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
// Package-wide variables make logging handy, packages can define log format and use it
// Recommended to call at system startup, not in business logic execution
// Unit tests show how to reset custom log printing
//
// SetLog 用自定义 zap.Logger 实例替换包级日志变量
// 当默认日志格式不满足需求时使用此函数
// 包级变量让日志使用更方便，其它包可以定义日志格式直接使用
// 推荐在系统启动时调用，而不要在业务逻辑执行期间调用
// 单元测试代码演示了如何重置自定义日志打印
func SetLog(zapLog *zap.Logger) {
	LOGGER = NewZap(zapLog)
	ZAP = LOGGER
	LOG = LOGGER.LOG // Functions below depend on this variable and will reconstruct new objects // 下面的函数依赖于此变量，它们会重新构造新对象
	SUG = LOGGER.SUG

	LOGS = NewSkipLogs(zapLog)
	ZAPS = NewSkipZaps(zapLog)
}
