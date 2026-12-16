package heap

import (
	"container/heap"
	"sort"
)

// HeapPush / HeapPop 走标准库的上浮下沉（h.Comp 自动累计比较次数）。
func HeapPush(h *MinHeap, v int) { heap.Push(h, v) }
func HeapPop(h *MinHeap) int     { return heap.Pop(h).(int) }

// BuildPush 逐个 push 建堆：每个元素上浮，理论 O(n log n)。
// 返回 (堆, 比较次数)。
func BuildPush(vals []int) (*MinHeap, int64) {
	h := &MinHeap{}
	h.Comp = 0
	for _, v := range vals {
		heap.Push(h, v)
	}
	return h, h.Comp
}

// BuildFloyd 自底向上 Floyd 建堆：从最后一个非叶节点下沉，理论 O(n)。
func BuildFloyd(vals []int) (*MinHeap, int64) {
	h := &MinHeap{Data: append([]int(nil), vals...)}
	h.Comp = 0
	heap.Init(h)
	return h, h.Comp
}

// SortTopK 全排序后取前 K 大（基准对照），返回升序，与 TopKSmall 口径一致。
func SortTopK(vals []int, k int) []int {
	d := append([]int(nil), vals...)
	sort.Sort(sort.Reverse(sort.IntSlice(d)))
	res := d[:k]
	sort.Ints(res)
	return res
}

// TopKSmall 用大小为 K 的小顶堆求前 K 大：来了更大的就顶掉堆顶（最小），再下沉归位。
// 返回 (升序的前 K 大, 比较次数)。比较次数口径 = 与堆顶比较 1 次 + 堆内上浮/下沉的 Less。
func TopKSmall(vals []int, k int) ([]int, int64) {
	h := &MinHeap{}
	h.Comp = 0
	var topCmp int64
	for _, v := range vals {
		if h.Len() < k {
			heap.Push(h, v)
		} else if v > h.Top() {
			topCmp++ // 与堆顶那一次比较（本题口径计入）
			heap.Pop(h)
			heap.Push(h, v)
		} else {
			topCmp++ // 比堆顶小，直接丢弃也要比一次
		}
	}
	return append([]int(nil), h.Data...), h.Comp + topCmp
}

// TopKBigWrong 故意用大顶堆求前 K 大（选反了）：大顶堆堆顶是「当前 K 个里最大的」，
// 新数比堆顶还大才替换——但这会把已经选中的大数踢掉，结果错误。
// 返回 (升序结果, 比较次数)，用于证明「大小顶堆选反」的代价不只是慢，是结果错。
func TopKBigWrong(vals []int, k int) ([]int, int64) {
	h := &MaxHeap{}
	h.Comp = 0
	var topCmp int64
	for _, v := range vals {
		if h.Len() < k {
			heap.Push(h, v)
		} else if v > h.Top() {
			topCmp++
			heap.Pop(h)
			heap.Push(h, v)
		} else {
			topCmp++
		}
	}
	res := append([]int(nil), h.Data...)
	sort.Ints(res)
	return res, h.Comp + topCmp
}
