// Package done: Simple error handling package with panic-based validation
// Panics on errors to reduce repeated error checks in Go code
// Supports validation functions that reduce boilerplate error handling
// Provides type-safe validation methods with inline assertions
//
// done: Go 错误处理简化包，基于 panic 的验证机制
// 错误时自动 panic，简化 Go 代码中的错误检查模式
// 支持验证函数，减少样板错误处理代码
// 提供类型安全的验证方法和内联断言
package done

import (
	"github.com/pkg/errors"
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
)

// Done panics and logs the stack trace if the error occurs, otherwise do nothing
// Done 当err非空时就panic且打印调用栈信息
func Done(err error) {
	panicOnCause(err, 2)
}

// Must panics and logs the stack trace if the error occurs, otherwise do nothing
// Must 当err非空时就panic且打印调用栈信息
func Must(err error) {
	panicOnCause(err, 2)
}

// Soft logs a warning and the stack trace if the error occurs, otherwise do nothing
// Soft 当err非空时就打印warning日志且打印调用栈信息
func Soft(err error) {
	warnOnCause(err, 2)
}

// panicOnCause logs and panics with cause itself when cause is not nil, so recover() gets the same error back
// skip counts the frames above panicOnCause to the line the log reports: 1 is the function that calls it, 2 the one above that
// Each exported function passes its own depth, so the log points at the code that uses done, not at a line inside done
//
// panicOnCause 在 cause 非空时打日志，并直接用 cause 触发 panic，recover() 拿到的就是原始错误
// skip 是从 panicOnCause 往上数、日志要报告的那一层：1 是直接调用方，2 是调用方的调用方
// 每个导出函数传自己的深度，日志就指向调用 done 的代码，而不是 done 内部的某一行
func panicOnCause(cause error, skip int) {
	if cause != nil {
		zaplog.LOGS.Skip(skip).WithOptions(zaplog.WithPanicCause(cause)).Panic("done", zap.Error(cause))
	}
}

// panicMismatch logs the message and panics with it, when a value does not match what the check wants
// skip counts the frames above panicMismatch, just as panicOnCause does
// The log shows the message without the stack the cause holds, since the log has the same stack of its own
//
// panicMismatch 在值不符合要求时，用消息生成的 error 打日志并触发 panic
// skip 的数法跟 panicOnCause 一样
// 日志里只写消息，不写 error 自带的调用栈，因为日志自己已经有同一份调用栈
func panicMismatch(skip int, format string, args ...any) {
	cause := errors.Errorf(format, args...)
	zaplog.LOGS.Skip(skip).WithOptions(zaplog.WithPanicCause(cause)).Panic("done", zap.String("error", cause.Error()))
}

// warnOnCause logs a warning when cause is not nil, skip has the same meaning as in panicOnCause
// warnOnCause 在 cause 非空时打告警日志，skip 的含义同 panicOnCause
func warnOnCause(cause error, skip int) {
	if cause != nil {
		zaplog.LOGS.Skip(skip).Warn("done", zap.Error(cause))
	}
}

// Fata logs the error and exits the process if an error occurs, otherwise does nothing
// Fata 当出错时就是调用 log.Fatal 退出系统，当不出错时就不做任何事情
func Fata(err error) {
	if err != nil {
		zaplog.LOGS.Skip1.Fatal("done", zap.Error(err))
	}
}
