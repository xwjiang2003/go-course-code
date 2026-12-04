package ds07list

import (
	"container/list"
	"testing"
)

var sinkInt int
var sinkElem *list.Element

// N 是讲稿统一的数据规模。
const N = 1024

// 追加：slice append vs list.PushBack。注意 list 预先不保留容量。
func BenchmarkAppendSlice(b *testing.B) {
	for i := 0; i < b.N; i++ {
		s := make([]int, 0, N)
		for j := 0; j < N; j++ {
			s = append(s, j)
		}
		sinkInt = s[N-1]
	}
}

func BenchmarkAppendList(b *testing.B) {
	for i := 0; i < b.N; i++ {
		l := list.New()
		for j := 0; j < N; j++ {
			l.PushBack(j)
		}
		sinkInt = l.Back().Value.(int)
	}
}

// 头插：slice 整体后移 vs list.PushFront。
func BenchmarkPrependSlice(b *testing.B) {
	for i := 0; i < b.N; i++ {
		s := make([]int, 0, N)
		for j := 0; j < N; j++ {
			s = append(s, 0)
			copy(s[1:], s[:N-1])
			s[0] = j
		}
		sinkInt = s[0]
	}
}

func BenchmarkPrependList(b *testing.B) {
	for i := 0; i < b.N; i++ {
		l := list.New()
		for j := 0; j < N; j++ {
			l.PushFront(j)
		}
		sinkInt = l.Front().Value.(int)
	}
}

// 顺序遍历：连续下标 vs 指针追逐（含 any 断言）。
func BenchmarkIterSlice(b *testing.B) {
	s := make([]int, N)
	for i := range s {
		s[i] = i
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sum := 0
		for j := 0; j < len(s); j++ {
			sum += s[j]
		}
		sinkInt = sum
	}
}

func BenchmarkIterList(b *testing.B) {
	l := list.New()
	for j := 0; j < N; j++ {
		l.PushBack(j)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sum := 0
		for e := l.Front(); e != nil; e = e.Next() {
			sum += e.Value.(int)
		}
		sinkInt = sum
	}
}

// 已知节点删除：持有 Element 句柄的 list.Remove vs slice 按下标删除后的搬移。
func BenchmarkRemoveKnownList(b *testing.B) {
	l := list.New()
	elems := make([]*list.Element, N)
	for j := 0; j < N; j++ {
		elems[j] = l.PushBack(j)
	}
	mid := elems[N/2]
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		l.Remove(mid)
		l.PushBack(0) // 保持规模，测纯删除-插回成本
		sinkElem = l.Front()
	}
}

func BenchmarkRemoveKnownSlice(b *testing.B) {
	s := make([]int, N)
	for i := range s {
		s[i] = i
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		copy(s[N/2:], s[N/2+1:])
		s[N-1] = 0
		sinkInt = s[N/2]
	}
}

// 装箱：list.Front().Value.(int) 的 any 断言 vs 直接取值。
func BenchmarkBoxedValue(b *testing.B) {
	l := list.New()
	l.PushBack(42)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkInt = l.Front().Value.(int)
	}
}

func BenchmarkDirectValue(b *testing.B) {
	v := 42
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkInt = v
	}
}

// Big = 16 个 int 的元素（128B）。用来验证「元素越大，slice 搬移越贵，链表才真正有机会」。
type Big [16]int

// 大元素下的已知节点删除：slice 要 memmove 128B × 剩余元素；list 只改两个指针。
func BenchmarkRemoveKnownSliceBig(b *testing.B) {
	s := make([]Big, N)
	for i := range s {
		s[i][0] = i
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		copy(s[N/2:], s[N/2+1:])
		s[N-1] = Big{}
		sinkBig = s[N/2]
	}
}

func BenchmarkRemoveKnownListBig(b *testing.B) {
	l := list.New()
	elems := make([]*list.Element, N)
	for j := 0; j < N; j++ {
		elems[j] = l.PushBack(Big{0: j})
	}
	mid := elems[N/2]
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		l.Remove(mid)
		mid = l.InsertAfter(Big{}, elems[N/2-1])
		sinkBig = mid.Value.(Big)
	}
}

var sinkBig Big

// 小规模追加：验证「规模越小，链表的分配劣势越明显」。
func BenchmarkAppendSliceSmall(b *testing.B) {
	for i := 0; i < b.N; i++ {
		s := make([]int, 0, 8)
		for j := 0; j < 8; j++ {
			s = append(s, j)
		}
		sinkInt = s[7]
	}
}

func BenchmarkAppendListSmall(b *testing.B) {
	for i := 0; i < b.N; i++ {
		l := list.New()
		for j := 0; j < 8; j++ {
			l.PushBack(j)
		}
		sinkInt = l.Back().Value.(int)
	}
}
