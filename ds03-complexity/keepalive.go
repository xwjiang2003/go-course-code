package ds03

import "runtime"

// Sink 是 package 级"汇点"。benchmark 里把结果写到它，编译器就不能把计算当作无用代码删掉。
var Sink int64

// SumLoop 求 0..n-1 的和。
func SumLoop(n int) int64 {
	var s int64
	for i := 0; i < n; i++ {
		s += int64(i)
	}
	return s
}

// SumDiscarded 计算完直接丢掉结果——这是 benchmark 里最常见的写法错误。
func SumDiscarded(n int) {
	_ = SumLoop(n)
}

// SumToSink 计算完写进 package 级变量，结果"活着"。
func SumToSink(n int) {
	Sink = SumLoop(n)
}

// SumKeepAlive 用 runtime.KeepAlive 告诉编译器：这个值在调用点之后仍然需要。
// 返回值用不上、但计算本身要保留时，用这个写法比 _ = x 更明确。
func SumKeepAlive(n int) {
	s := SumLoop(n)
	runtime.KeepAlive(s)
}
