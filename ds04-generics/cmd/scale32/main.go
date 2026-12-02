// 泛型栈实例化 32 种元素类型的体积样本。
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
type T16 struct{ A, B int64 }
type T17 struct{ A, B int64 }
type T18 struct{ A, B int64 }
type T19 struct{ A, B int64 }
type T20 struct{ A, B int64 }
type T21 struct{ A, B int64 }
type T22 struct{ A, B int64 }
type T23 struct{ A, B int64 }
type T24 struct{ A, B int64 }
type T25 struct{ A, B int64 }
type T26 struct{ A, B int64 }
type T27 struct{ A, B int64 }
type T28 struct{ A, B int64 }
type T29 struct{ A, B int64 }
type T30 struct{ A, B int64 }
type T31 struct{ A, B int64 }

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
	s16 := g.NewStack[T16](8)
	for j := 0; j < 8; j++ {
		s16.Push(T16{A: int64(j), B: int64(j * 2)})
	}
	s17 := g.NewStack[T17](8)
	for j := 0; j < 8; j++ {
		s17.Push(T17{A: int64(j), B: int64(j * 2)})
	}
	s18 := g.NewStack[T18](8)
	for j := 0; j < 8; j++ {
		s18.Push(T18{A: int64(j), B: int64(j * 2)})
	}
	s19 := g.NewStack[T19](8)
	for j := 0; j < 8; j++ {
		s19.Push(T19{A: int64(j), B: int64(j * 2)})
	}
	s20 := g.NewStack[T20](8)
	for j := 0; j < 8; j++ {
		s20.Push(T20{A: int64(j), B: int64(j * 2)})
	}
	s21 := g.NewStack[T21](8)
	for j := 0; j < 8; j++ {
		s21.Push(T21{A: int64(j), B: int64(j * 2)})
	}
	s22 := g.NewStack[T22](8)
	for j := 0; j < 8; j++ {
		s22.Push(T22{A: int64(j), B: int64(j * 2)})
	}
	s23 := g.NewStack[T23](8)
	for j := 0; j < 8; j++ {
		s23.Push(T23{A: int64(j), B: int64(j * 2)})
	}
	s24 := g.NewStack[T24](8)
	for j := 0; j < 8; j++ {
		s24.Push(T24{A: int64(j), B: int64(j * 2)})
	}
	s25 := g.NewStack[T25](8)
	for j := 0; j < 8; j++ {
		s25.Push(T25{A: int64(j), B: int64(j * 2)})
	}
	s26 := g.NewStack[T26](8)
	for j := 0; j < 8; j++ {
		s26.Push(T26{A: int64(j), B: int64(j * 2)})
	}
	s27 := g.NewStack[T27](8)
	for j := 0; j < 8; j++ {
		s27.Push(T27{A: int64(j), B: int64(j * 2)})
	}
	s28 := g.NewStack[T28](8)
	for j := 0; j < 8; j++ {
		s28.Push(T28{A: int64(j), B: int64(j * 2)})
	}
	s29 := g.NewStack[T29](8)
	for j := 0; j < 8; j++ {
		s29.Push(T29{A: int64(j), B: int64(j * 2)})
	}
	s30 := g.NewStack[T30](8)
	for j := 0; j < 8; j++ {
		s30.Push(T30{A: int64(j), B: int64(j * 2)})
	}
	s31 := g.NewStack[T31](8)
	for j := 0; j < 8; j++ {
		s31.Push(T31{A: int64(j), B: int64(j * 2)})
	}
	v, _ := s0.Pop()
	fmt.Println(v)
}
