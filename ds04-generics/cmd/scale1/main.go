// 泛型栈实例化 1 种元素类型的体积样本。
package main

import (
	"fmt"

	g "ds04generics"
)

type T0 struct{ A, B int64 }

func main() {
	s0 := g.NewStack[T0](8)
	for j := 0; j < 8; j++ {
		s0.Push(T0{A: int64(j), B: int64(j * 2)})
	}
	v, _ := s0.Pop()
	fmt.Println(v)
}
