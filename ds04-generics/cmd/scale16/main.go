// 泛型栈实例化 16 种元素类型的体积样本。
package main

import (
	"fmt"

	g "ds04generics"
)

type T0 struct{ A, B int64 }
type T1 struct{ A, B int64 }
type T2 struct{ A, B int64 }
type T3 struct{ A, B int64 }
type T4 struct{ A, B int64 }
type T5 struct{ A, B int64 }
type T6 struct{ A, B int64 }
type T7 struct{ A, B int64 }
type T8 struct{ A, B int64 }
type T9 struct{ A, B int64 }
type T10 struct{ A, B int64 }
type T11 struct{ A, B int64 }
type T12 struct{ A, B int64 }
type T13 struct{ A, B int64 }
type T14 struct{ A, B int64 }
type T15 struct{ A, B int64 }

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
	s4 := g.NewStack[T4](8)
	for j := 0; j < 8; j++ {
		s4.Push(T4{A: int64(j), B: int64(j * 2)})
	}
	s5 := g.NewStack[T5](8)
	for j := 0; j < 8; j++ {
		s5.Push(T5{A: int64(j), B: int64(j * 2)})
	}
	s6 := g.NewStack[T6](8)
	for j := 0; j < 8; j++ {
		s6.Push(T6{A: int64(j), B: int64(j * 2)})
	}
	s7 := g.NewStack[T7](8)
	for j := 0; j < 8; j++ {
		s7.Push(T7{A: int64(j), B: int64(j * 2)})
	}
	s8 := g.NewStack[T8](8)
	for j := 0; j < 8; j++ {
		s8.Push(T8{A: int64(j), B: int64(j * 2)})
	}
	s9 := g.NewStack[T9](8)
	for j := 0; j < 8; j++ {
		s9.Push(T9{A: int64(j), B: int64(j * 2)})
	}
	s10 := g.NewStack[T10](8)
	for j := 0; j < 8; j++ {
		s10.Push(T10{A: int64(j), B: int64(j * 2)})
	}
	s11 := g.NewStack[T11](8)
	for j := 0; j < 8; j++ {
		s11.Push(T11{A: int64(j), B: int64(j * 2)})
	}
	s12 := g.NewStack[T12](8)
	for j := 0; j < 8; j++ {
		s12.Push(T12{A: int64(j), B: int64(j * 2)})
	}
	s13 := g.NewStack[T13](8)
	for j := 0; j < 8; j++ {
		s13.Push(T13{A: int64(j), B: int64(j * 2)})
	}
	s14 := g.NewStack[T14](8)
	for j := 0; j < 8; j++ {
		s14.Push(T14{A: int64(j), B: int64(j * 2)})
	}
	s15 := g.NewStack[T15](8)
	for j := 0; j < 8; j++ {
		s15.Push(T15{A: int64(j), B: int64(j * 2)})
	}
	v, _ := s0.Pop()
	fmt.Println(v)
}
