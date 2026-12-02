// any 栈存 32 种类型的体积样本，和 scale32 做公平对照。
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
	s := g.NewAnyStack(32 * 8)
	for j := 0; j < 8; j++ {
		s.Push(T0{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T1{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T2{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T3{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T4{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T5{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T6{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T7{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T8{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T9{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T10{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T11{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T12{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T13{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T14{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T15{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T16{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T17{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T18{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T19{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T20{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T21{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T22{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T23{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T24{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T25{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T26{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T27{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T28{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T29{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T30{A: int64(j), B: int64(j * 2)})
	}
	for j := 0; j < 8; j++ {
		s.Push(T31{A: int64(j), B: int64(j * 2)})
	}
	v, _ := s.Pop()
	fmt.Println(v)
}
