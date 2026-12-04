// Package ds07list 是第 07 集「链表与 container/list」的讲稿事实源。
// 所有进片数字必须由本包的 trace / benchmark 实测产出，并由 verify_test.go 断言。
package ds07list

import (
	"container/list"
	"fmt"
	"strings"
	"unsafe"
)

const LineSize = 64 // x86-64 cache line 字节数

// AddrTrace 记录同一种子下 slice 与 list 装 n 个数时的真实地址、步长与 cache line 占用。
type AddrTrace struct {
	Kind       string
	N          int
	ElemSize   int
	FirstAddr  uintptr
	LastAddr   uintptr
	Steps      []int64 // 相邻节点地址差
	SpanBytes  int64   // last - first
	CacheLines int     // 覆盖的 64B cache line 数
}

// TraceSlice 用 []int 装 n 个数，返回地址轨迹。
func TraceSlice(n int) AddrTrace {
	s := make([]int, n)
	for i := range s {
		s[i] = i
	}
	t := AddrTrace{Kind: "slice", N: n, ElemSize: int(unsafe.Sizeof(s[0]))}
	t.FirstAddr = uintptr(unsafe.Pointer(&s[0]))
	t.LastAddr = uintptr(unsafe.Pointer(&s[n-1]))
	for i := 1; i < n; i++ {
		t.Steps = append(t.Steps, int64(uintptr(unsafe.Pointer(&s[i])))-int64(uintptr(unsafe.Pointer(&s[i-1]))))
	}
	t.SpanBytes = int64(t.LastAddr) - int64(t.FirstAddr)
	t.CacheLines = cacheLines(t.FirstAddr, t.LastAddr, t.ElemSize)
	return t
}

// TraceList 用 container/list 装 n 个数，返回地址轨迹。keepAlive 防止节点被 GC 回收后地址复用。
func TraceList(n int, churn bool) (AddrTrace, []*list.Element) {
	l := list.New()
	var elems []*list.Element
	for i := 0; i < n; i++ {
		elems = append(elems, l.PushBack(i))
	}
	if churn {
		// 交替删除一半、再补回一半，制造分配器 span 上的空洞
		for i := 0; i < n; i += 2 {
			l.Remove(elems[i])
		}
		for i := 0; i < n; i += 2 {
			elems[i] = l.PushBack(1000 + i)
		}
	}
	// 按链表顺序收集地址
	var addrs []uintptr
	for e := l.Front(); e != nil; e = e.Next() {
		addrs = append(addrs, uintptr(unsafe.Pointer(e)))
	}
	t := AddrTrace{Kind: "list", N: n, ElemSize: int(unsafe.Sizeof(list.Element{}))}
	if len(addrs) > 0 {
		t.FirstAddr, t.LastAddr = addrs[0], addrs[len(addrs)-1]
		for i := 1; i < len(addrs); i++ {
			t.Steps = append(t.Steps, int64(addrs[i])-int64(addrs[i-1]))
		}
		t.SpanBytes = int64(t.LastAddr) - int64(t.FirstAddr)
		t.CacheLines = cacheLines(t.FirstAddr, t.LastAddr, t.ElemSize)
	}
	return t, elems
}

func cacheLines(first, last uintptr, elemSize int) int {
	if elemSize <= 0 {
		return 0
	}
	start := first / LineSize
	end := (last + uintptr(elemSize-1)) / LineSize
	return int(end - start + 1)
}

// FmtTrace 输出稳定的单行格式，供 cmd/trace 与 verify 共用。
func FmtTrace(t AddrTrace) string {
	steps := make([]string, 0, len(t.Steps))
	for _, s := range t.Steps {
		steps = append(steps, fmt.Sprintf("%d", s))
	}
	return fmt.Sprintf("%s n=%d elem=%dB span=%dB lines=%d steps=[%s]",
		t.Kind, t.N, t.ElemSize, t.SpanBytes, t.CacheLines, strings.Join(steps, ","))
}

// TraceAll 输出讲稿要引用的全部地址事实。
func TraceAll() string {
	sl := TraceSlice(8)
	l1, _ := TraceList(8, false)
	l2, _ := TraceList(8, true)
	return strings.Join([]string{
		FmtTrace(sl),
		FmtTrace(l1),
		FmtTrace(l2),
		fmt.Sprintf("ElementSize=%dB IntSize=%dB", unsafe.Sizeof(list.Element{}), unsafe.Sizeof(int(0))),
	}, "\n")
}
