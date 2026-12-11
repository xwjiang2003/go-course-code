// probe 用 unsafe 镜像 sync.Map 的内部布局，逐步打印 read/dirty/misses 的真实状态。
// 只读取字段值，不修改内部结构；Go 1.25 amd64 布局：mu(8) read ptr(8) dirty map(8) misses(8)。
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"unsafe"
)

// mapMirror 必须与 sync.Map 字段顺序/大小一致；noCopy 是零大小字段，省略不影响偏移。
type mapMirror struct {
	mu     sync.Mutex
	read   atomic.Pointer[readOnlyMirror]
	dirty  map[any]*entryMirror
	misses int
}

type readOnlyMirror struct {
	m       map[any]*entryMirror
	amended bool
}

type entryMirror struct {
	p atomic.Pointer[any]
}

func view(m *sync.Map) *mapMirror { return (*mapMirror)(unsafe.Pointer(m)) }

func snap(label string, m *sync.Map) {
	v := view(m)
	ro := v.read.Load()
	rlen, amended := 0, false
	if ro != nil {
		rlen = len(ro.m)
		amended = ro.amended
	}
	dlen := 0
	if v.dirty != nil {
		dlen = len(v.dirty)
	}
	fmt.Printf("%-34s read.len=%-3d amended=%-5v dirty.len=%-3d misses=%d\n",
		label, rlen, amended, dlen, v.misses)
}

func main() {
	var m sync.Map
	snap("0 零值", &m)

	m.Store("k1", 1)
	snap("1 Store(k1)", &m)
	m.Store("k2", 2)
	snap("2 Store(k2)  [dirty有2键]", &m)

	v, ok := m.Load("k1") // 在 dirty 不在 read → 慢路径 miss
	snap(fmt.Sprintf("3 Load(k1) hit=%v val=%v [miss+1]", ok, v), &m)
	v, ok = m.Load("k1") // 再 miss 一次 → 达到 len(dirty)=2 → 提升
	snap(fmt.Sprintf("4 Load(k1) hit=%v val=%v [miss=2 触发提升]", ok, v), &m)
	v, ok = m.Load("k1") // 提升后 read 命中 → 快路径，miss 不变
	snap(fmt.Sprintf("5 Load(k1) hit=%v val=%v [read命中]", ok, v), &m)

	// entry 原子替换：Store 已存在的键，只改 entry.p，read 指针/条目地址不变。
	ro := view(&m).read.Load()
	e1 := ro.m["k1"]
	m.Store("k1", 100)
	ro2 := view(&m).read.Load()
	e2 := ro2.m["k1"]
	val := -1
	if pv := e2.p.Load(); pv != nil {
		if n, ok := (*pv).(int); ok {
			val = n
		}
	}
	fmt.Printf("6 Store(k1,100) entry同地址=%v read指针同=%v 新值=%d\n",
		e1 == e2, ro == ro2, val)

	// 提升后再写入新键 → amended 重新置 true，dirty 从 read 浅拷贝重建。
	m.Store("k3", 3)
	snap("7 Store(k3) [重建dirty]", &m)

	// 读一个压根不存在的键 → 慢路径也 miss。
	m.Load("no-such-key")
	snap("8 Load(不存在) [miss+1]", &m)
}

func deref(p *int) int {
	if p == nil {
		return -1
	}
	return *p
}
