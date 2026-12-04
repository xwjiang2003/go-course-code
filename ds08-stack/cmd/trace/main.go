package main

import (
	"fmt"
	"runtime"

	"ds08stack"
)

// 注意：runtime.Stack 返回的是 traceback 文本长度，不是 goroutine 栈大小。
// 这里用它作为「调用帧数增长」的间接度量；栈大小本身是运行时设计值
// （新 goroutine 初始 2KB，按需增长），不从这个函数读取。
func recurse(n int, buf []byte) int {
	if n == 0 {
		return runtime.Stack(buf, false)
	}
	var pad [512]byte
	pad[0] = byte(n)
	return recurse(n-1, buf) + int(pad[0])&0
}

func main() {
	fmt.Println("depth,traceBytes")
	buf := make([]byte, 1<<20)
	for _, d := range []int{1, 2, 4, 8, 16, 32, 64, 128} {
		fmt.Printf("%d,%d\n", d, recurse(d, buf))
	}
	fmt.Println("-- escape samples --")
	p := ds08stack.EscapeReturnPtr()
	cl := ds08stack.EscapeClosure()
	s := ds08stack.EscapeSlice()
	fmt.Println(*p, cl(), s[0])
}
