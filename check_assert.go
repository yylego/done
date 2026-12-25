package done

import (
	"fmt"
	"reflect"
)

// The functions below hold the checks that the exported functions and methods share
// When a check fails, it goes through panicMismatch, so each failure leaves a log at the code that uses done
// skip counts the frames above the function to the line the log reports, see panicOnCause
//
// 下面是导出函数和方法共用的检查
// 检查不通过时都走 panicMismatch，每一种失败都会留下日志，指向调用 done 的代码
// skip 是从该函数往上数、日志要报告的那一层，见 panicOnCause

// assertNonZero checks that the value is not zero, name is the word the message shows
// assertNonZero 检查值非零，name 是消息里写的那个词
func assertNonZero[V comparable](v V, name string, skip int) {
	var zero V
	if v == zero {
		panicMismatch(skip+1, "SHOULD BE %s BUT IS ZERO", name)
	}
}

// assertZero checks that the value is zero, name is the word the message shows
// assertZero 检查值是零值，name 是消息里写的那个词
func assertZero[V comparable](v V, name string, skip int) {
	var zero V
	if v != zero {
		panicMismatch(skip+1, "SHOULD BE %s BUT NOT %s", name, name)
	}
}

// assertFull checks that the pointer is present
// assertFull 检查指针非 nil
func assertFull[T any](v *T, skip int) {
	if v == nil {
		panicMismatch(skip+1, "SHOULD BE FULL BUT IS NULL")
	}
}

// assertNull checks that the pointer is absent
// assertNull 检查指针是 nil
func assertNull[T any](v *T, skip int) {
	if v != nil {
		panicMismatch(skip+1, "SHOULD BE NULL BUT IS FULL")
	}
}

// assertSame checks that the value equals the wanted one
// assertSame 检查值等于期望值
func assertSame[V comparable](v V, want V, skip int) {
	if v != want {
		panicMismatch(skip+1, "SHOULD BE SAME BUT IS DIFFERENT. v=%s want=%s", formatValue(v), formatValue(want))
	}
}

// assertDiff checks that the value differs from the unwanted one
// assertDiff 检查值不等于给定值
func assertDiff[V comparable](v V, unwanted V, skip int) {
	if v == unwanted {
		panicMismatch(skip+1, "SHOULD BE DIFFERENT BUT IS SAME. v=%s", formatValue(v))
	}
}

// formatValue quotes strings, so blank ones and spaces show up, and prints the rest using the format of its type, such as 1s
// formatValue 给字符串加引号，空串和空格才看得出来；其余按类型自己的显示方式输出，比如 1s
func formatValue(v any) string {
	if reflect.ValueOf(v).Kind() == reflect.String {
		return fmt.Sprintf("%q", v)
	}
	return fmt.Sprintf("%v", v)
}

// assertTrue checks that the value is true
// assertTrue 检查值是 true
func assertTrue(v bool, skip int) {
	if !v {
		panicMismatch(skip+1, "SHOULD BE TRUE BUT IS FALSE")
	}
}

// assertFalse checks that the value is false
// assertFalse 检查值是 false
func assertFalse(v bool, skip int) {
	if v {
		panicMismatch(skip+1, "SHOULD BE FALSE BUT IS TRUE")
	}
}

// assertSome checks that the slice / map with this size has elements
// assertSome 检查这个大小的切片或 map 有元素
func assertSome(size int, skip int) {
	if size == 0 {
		panicMismatch(skip+1, "SHOULD HAVE SOME BUT IS NONE")
	}
}

// assertNone checks that the slice / map with this size has no elements
// assertNone 检查这个大小的切片或 map 是空的
func assertNone(size int, skip int) {
	if size != 0 {
		panicMismatch(skip+1, "SHOULD BE NONE BUT HAVE SOME. size=%d", size)
	}
}

// assertSize checks that the size equals the wanted one
// assertSize 检查大小等于期望值
func assertSize(size int, want int, skip int) {
	if size != want {
		panicMismatch(skip+1, "SIZE IS NOT SAME. size=%d want=%d", size, want)
	}
}
