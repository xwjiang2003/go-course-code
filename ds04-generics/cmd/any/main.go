// any 版体积样本：只有一份栈代码，但每次操作要装箱/断言。
package main

import (
	"fmt"

	g "ds04generics"
)

func main() {
	s := g.NewAnyStack(16)
	for i := 0; i < 10; i++ {
		s.Push(i)
	}
	for i := 0; i < 10; i++ {
		s.Push(g.Pair{A: int64(i), B: int64(i * 2)})
	}
	for i := 0; i < 10; i++ {
		s.Push(fmt.Sprintf("k%d", i))
	}
	v, _ := s.Pop()
	fmt.Println(v)
}
