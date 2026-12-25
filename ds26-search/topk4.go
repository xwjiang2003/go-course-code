// Package ds26 实现 Top-K 四种解法、第 K 大快选与 Two-Sum。
package ds26

import (
	"container/heap"
	"errors"
	"slices"
)

// ErrValueRangeTooWide 表示计数排序所需的值域超出工程可分配范围。
var ErrValueRangeTooWide = errors.New("counting range too wide")

// SortTopK 全排序取前 K 大（降序），不修改入参。时间复杂度 O(n log n)，额外内存 O(n)。
func SortTopK(a []int, k int) []int {
	if k <= 0 {
		return []int{}
	}
	b := slices.Clone(a)
	slices.Sort(b)
	if k > len(b) {
		k = len(b)
	}
	out := make([]int, k)
	for i := 0; i < k; i++ {
		out[i] = b[len(b)-1-i]
	}
	return out
}

// intHeap 小根堆：堆顶始终是当前 Top-K 中最小的那个。
type intHeap []int

func (h intHeap) Len() int           { return len(h) }
func (h intHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h intHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *intHeap) Push(x any)        { *h = append(*h, x.(int)) }
func (h *intHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

// HeapTopK 只维护 K 个槽的小根堆，返回降序 Top-K。额外内存 O(K)。
func HeapTopK(a []int, k int) []int {
	if k <= 0 {
		return []int{}
	}
	if k > len(a) {
		k = len(a)
	}
	h := make(intHeap, 0, k)
	for _, v := range a {
		if len(h) < k {
			heap.Push(&h, v)
		} else if v > h[0] {
			h[0] = v
			heap.Fix(&h, 0)
		}
	}
	n := len(h)
	out := make([]int, n)
	for i := 0; i < n; i++ {
		out[n-1-i] = heap.Pop(&h).(int)
	}
	return out
}

// QuickSelectTopK 三路切分快选取前 K 大（降序），平均 O(n)，不保证整体有序。
func QuickSelectTopK(a []int, k int) []int {
	if k <= 0 {
		return []int{}
	}
	b := slices.Clone(a)
	if k > len(b) {
		k = len(b)
	}
	lo, hi := 0, len(b)-1
	for lo < hi {
		pivot := b[lo+(hi-lo)/2]
		lt, i, gt := lo, lo, hi // [lo,lt) > pivot, [lt,gt] == pivot, (gt,hi] < pivot
		for i <= gt {
			switch {
			case b[i] > pivot:
				b[lt], b[i] = b[i], b[lt]
				lt++
				i++
			case b[i] < pivot:
				b[i], b[gt] = b[gt], b[i]
				gt--
			default:
				i++
			}
		}
		if k-1 < lt {
			hi = lt - 1
		} else if k-1 > gt {
			lo = gt + 1
		} else {
			break
		}
	}
	// 此时 b[:k] 一定是最大的 K 个元素（集合正确），只需把这 K 个排成降序
	slices.Sort(b[:k])
	out := make([]int, k)
	for i := 0; i < k; i++ {
		out[i] = b[k-1-i]
	}
	return out
}

// CountTopK 计数排序取前 K 大（降序），仅适用于值域有限的整数。
// maxVal 超过 10_000_000 直接拒绝分配，避免值域放大时内存爆掉。
func CountTopK(a []int, k int, maxVal int) ([]int, error) {
	if k <= 0 {
		return []int{}, nil
	}
	if maxVal < 0 || maxVal > 10_000_000 {
		return nil, ErrValueRangeTooWide
	}
	cnt := make([]int, maxVal+1)
	for _, v := range a {
		if v >= 0 && v <= maxVal {
			cnt[v]++
		}
	}
	out := make([]int, 0, k)
	for v := maxVal; v >= 0 && len(out) < k; v-- {
		for c := 0; c < cnt[v] && len(out) < k; c++ {
			out = append(out, v)
		}
	}
	return out, nil
}
