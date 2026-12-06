package ds09queue

import (
	"fmt"
	"strings"
)

// TraceAll 用真实对象跑一遍稳态进出，输出可断言的轨迹文本。
// 目的：把「窗口啃食 vs 环形复用」从"想当然"变成可复现的观测。
func TraceAll() string {
	var b strings.Builder

	b.WriteString("=== naive: q=q[1:] 出队 + append 入队 ===\n")
	const K = 8
	n := NewNaive(K * 2)
	for i := 0; i < K; i++ {
		n.Push(i)
	}
	b.WriteString(fmt.Sprintf("start: len=%d cap=%d\n", n.Len(), n.Cap()))
	lastCap := n.Cap()
	slide, realloc := 0, 0
	for step := 0; step < 3*K; step++ {
		n.Pop()
		n.Push(step + K)
		c := n.Cap()
		if c < lastCap {
			slide++
		}
		if c > lastCap {
			realloc++
			b.WriteString(fmt.Sprintf("step=%-3d REALLOC cap %d->%d reallocs=%d\n", step, lastCap, c, realloc))
		}
		lastCap = c
	}
	b.WriteString(fmt.Sprintf("ops=%d slide=%d realloc=%d end_cap=%d\n", 3*K, slide, realloc, n.Cap()))

	b.WriteString("=== ring: head/tail 取模 ===\n")
	r := NewRing(K)
	base := r.BufAddr()
	changed := 0
	for step := 0; step < 3*K; step++ {
		r.Push(step)
		r.Pop()
		if r.BufAddr() != base {
			changed++
		}
	}
	b.WriteString(fmt.Sprintf("ops=%d buf_addr_changes=%d cap=%d base=0x%x\n", 3*K, changed, r.Cap(), base))

	b.WriteString("=== ring 满/空边界 ===\n")
	r2 := NewRing(3) // buf 长度 4，可容纳 3 个
	b.WriteString(fmt.Sprintf("empty_ok=%v\n", func() bool { _, ok := r2.Pop(); return !ok }()))
	pushOK := []bool{r2.Push(1), r2.Push(2), r2.Push(3), r2.Push(4)}
	b.WriteString(fmt.Sprintf("push3=%v full_rejected=%v len=%d\n",
		pushOK[2], !pushOK[3], r2.Len()))
	v1, _ := r2.Pop()
	b.WriteString(fmt.Sprintf("pop=%d len=%d\n", v1, r2.Len()))

	b.WriteString("=== deque: 两端进出 ===\n")
	d := NewDeque(4)
	d.PushBack(2)
	d.PushFront(1)
	d.PushFront(0)
	d.PushBack(3)
	p4 := d.PushBack(4) // 应被拒（容量 4 已满）
	f, _ := d.PopFront()
	bk, _ := d.PopBack()
	b.WriteString(fmt.Sprintf("front=%d back=%d overflow_rejected=%v len=%d\n", f, bk, !p4, d.Len()))

	return b.String()
}
