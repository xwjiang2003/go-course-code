package main

import (
	"fmt"
	"os"
	"strconv"
)

// deepRecurse 极简递归：无局部数组、无调用，每层只几个字节的栈帧。
// //go:noinline 防止被优化成循环。
//
//go:noinline
func deepRecurse(n int) int {
	if n == 0 {
		return 0
	}
	return deepRecurse(n-1) + 1
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Println("usage: deeprec <depth> [depth...]")
		os.Exit(2)
	}
	for _, a := range args {
		n, err := strconv.Atoi(a)
		if err != nil {
			fmt.Printf("bad depth %q: %v\n", a, err)
			os.Exit(2)
		}
		got := deepRecurse(n)
		fmt.Printf("递归深度 %d -> 返回 %d OK\n", n, got)
	}
}
