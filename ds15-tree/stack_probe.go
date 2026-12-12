package tree

import "runtime"

// DeepRecurse 递归 depth 层，在最深处用 runtime.Stack 抓取当前 goroutine 的栈回溯。
// 返回的是回溯文本的字节数——栈帧越多，回溯文本越长；它反映栈帧数量，
// 不是栈占用的精确字节数（Go 没有公开精确查询 goroutine 已用栈字节的 API）。
//
//go:noinline
func DeepRecurse(depth int, buf []byte) int {
	if depth == 0 {
		return runtime.Stack(buf, false)
	}
	// 局部数组防止编译器把递归优化掉（即便如此仍会被部分优化，见 README）。
	var pad [64]byte
	pad[0] = byte(depth)
	pad[63] = byte(depth)
	n := DeepRecurse(depth-1, buf)
	return n + int(pad[0]) + int(pad[63])
}

// StackTraceBytes 观测给定递归深度下的栈回溯文本长度。
func StackTraceBytes(depth int) int {
	buf := make([]byte, 4<<20)
	return DeepRecurse(depth, buf)
}
