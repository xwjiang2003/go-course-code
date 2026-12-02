// 泛型栈实例化 4 种元素类型的体积样本。
package main

import (
	"fmt"

	g "ds04generics"
)

type T0 struct{ A, B int64 }
type T1 struct{ A, B int64 }
type T2 struct{ A, B int64 }
type T3 struct{ A, B int64 }

func main() {
	s0 := g.NewStack[T0](8)
	for j := 0; j < 8; j++ {
		s0.Push(T0{A: int64(j), B: int64(j * 2)})
	}
	s1 := g.NewStack[T1](8)
	for j := 0; j < 8; j++ {
		s1.Push(T1{A: int64(j), B: int64(j * 2)})
	}
	s2 := g.NewStack[T2](8)
	for j := 0; j < 8; j++ {
		s2.Push(T2{A: int64(j), B: int64(j * 2)})
	}
	s3 := g.NewStack[T3](8)
	for j := 0; j < 8; j++ {
		s3.Push(T3{A: int64(j), B: int64(j * 2)})
	}
	v, _ := s0.Pop()
	fmt.Println(v)
}
