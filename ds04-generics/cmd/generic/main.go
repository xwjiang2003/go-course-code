// 泛型版体积样本：编译期为每种元素类型生成专用栈。
package main

import (
	"fmt"

	g "ds04generics"
)

func main() {
	si := g.NewStack[int](16)
	for i := 0; i < 10; i++ {
		si.Push(i)
	}
	sp := g.NewStack[g.Pair](16)
	for i := 0; i < 10; i++ {
		sp.Push(g.Pair{A: int64(i), B: int64(i * 2)})
	}
	ss := g.NewStack[string](16)
	for i := 0; i < 10; i++ {
		ss.Push(fmt.Sprintf("k%d", i))
	}
	v, _ := si.Pop()
	p, _ := sp.Pop()
	s, _ := ss.Pop()
	fmt.Println(v, p, s)
}
