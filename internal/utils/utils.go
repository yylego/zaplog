// Package utils: Support functions used within the zaplog package
// Provides generic operations and string processing functions
//
// utils: zaplog 包使用的内部函数
// 提供泛型操作函数和字符串处理函数
package utils

import "net/url"

// GetValuePointer returns a pointer to the given value
// Provides a pointer to the argument stored in v, including constants and computed values
//
// GetValuePointer 返回给定值的指针
// 当需要常量或临时值的指针时很有用
func GetValuePointer[T any](v T) *T {
	return &v
}

// PathUnescape decodes URL path-encoded string
// Returns source string if decoding fails
//
// PathUnescape 解码 URL 路径编码的字符串
// 如果解码失败则返回源字符串
func PathUnescape(raw string) string {
	res, err := url.PathUnescape(raw) // Handle non-ASCII characters // 处理非 ASCII 字符
	if err != nil {
		return raw // Return the source string on error // 出错时返回原始值
	}
	return res
}

// RemoveDuplicate removes duplicate elements from slice and keeps the sequence
// Uses map-based seen tracking
//
// RemoveDuplicate 移除切片中的重复元素并保持顺序
// 使用基于 map 的已见追踪
func RemoveDuplicate[T comparable](values []T) []T {
	results := make([]T, 0, len(values))
	seen := make(map[T]struct{}, len(values))
	for _, v := range values {
		if _, ok := seen[v]; !ok {
			seen[v] = struct{}{}
			results = append(results, v)
		}
	}
	return results
}
