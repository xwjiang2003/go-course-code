// Package ds06append 是第 06 集「slice 扩容源码拆解」的讲稿代码。
// 所有事实以本机 Go 1.25.14 的 runtime/slice.go 与实测为准。
package ds06append

import (
	"fmt"
	"strings"
	"unsafe"
)

// CapSequence 逐个 append 并记录 cap 发生变化时的值。
// 返回 []int{初始cap, 第1次扩容后的cap, ...}。
func CapSequence(initCap, appends int) []int {
	s := make([]int, 0, initCap)
	caps := []int{cap(s)}
	start := cap(s) - len(s)
	for i := 0; i < appends; i++ {
		s = append(s, i)
		if cap(s) != caps[len(caps)-1] {
			caps = append(caps, cap(s))
		}
	}
	_ = start
	return caps
}

// CapSequenceByte 用 []byte（元素 1 字节）记录 cap 序列，验证 roundupsize 的元素大小依赖。
func CapSequenceByte(initCap, appends int) []int {
	s := make([]byte, 0, initCap)
	caps := []int{cap(s)}
	for i := 0; i < appends; i++ {
		s = append(s, byte(i))
		if cap(s) != caps[len(caps)-1] {
			caps = append(caps, cap(s))
		}
	}
	return caps
}

// Pair 是 16 字节元素，验证非 PtrSize 的 2 次幂大小走哪条分支。
type Pair struct {
	A int64
	B int64
}

// CapSequencePair 用 []Pair（元素 16 字节）记录 cap 序列。
func CapSequencePair(initCap, appends int) []int {
	s := make([]Pair, 0, initCap)
	caps := []int{cap(s)}
	for i := 0; i < appends; i++ {
		s = append(s, Pair{int64(i), int64(i)})
		if cap(s) != caps[len(caps)-1] {
			caps = append(caps, cap(s))
		}
	}
	return caps
}

// AppendOne 批量 append num 个元素（用于验证判定门①：newLen > 2*oldCap 直接返回 newLen）。
func AppendOne(initCap, num int) (newCap int) {
	s := make([]int, 0, initCap)
	more := make([]int, num)
	s = append(s, more...)
	return cap(s)
}

// DataAddr 返回切片的底层数组首地址，用于展示扩容前后的地址变化。
func DataAddr(s []int) uintptr {
	return uintptr(unsafe.Pointer(unsafe.SliceData(s)))
}

// TraceResult 是一次扩容追踪的结果。
type TraceResult struct {
	Caps  []int
	Addrs []uintptr
}

// TraceWithAddr 记录每次 cap 变化时的底层数组地址。
func TraceWithAddr(initCap, appends int) TraceResult {
	s := make([]int, 0, initCap)
	caps := []int{cap(s)}
	addrs := []uintptr{DataAddr(s)}
	for i := 0; i < appends; i++ {
		s = append(s, i)
		if cap(s) != caps[len(caps)-1] {
			caps = append(caps, cap(s))
			addrs = append(addrs, DataAddr(s))
		}
	}
	return TraceResult{caps, addrs}
}

// FormatCaps 把 cap 序列格式化成 "1,2,4,8" 便于落盘比对。
func FormatCaps(caps []int) string {
	parts := make([]string, len(caps))
	for i, c := range caps {
		parts[i] = fmt.Sprintf("%d", c)
	}
	return strings.Join(parts, ",")
}

// NextCapModel 是 Go 1.25 nextslicecap 的 Go 层等价实现（不含 roundupsize）。
// 用于讲稿展示"源码公式算出的 cap"和"最终 cap"的差异。
func NextCapModel(newLen, oldCap int) int {
	newcap := oldCap
	doublecap := newcap + newcap
	if newLen > doublecap {
		return newLen
	}
	const threshold = 256
	if oldCap < threshold {
		return doublecap
	}
	for {
		newcap += (newcap + 3*threshold) >> 2
		if uint(newcap) >= uint(newLen) {
			break
		}
	}
	if newcap <= 0 {
		return newLen
	}
	return newcap
}
