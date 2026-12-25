package ds26

import (
	"container/heap"
	"slices"
)

// InsertStep 插入排序逐格回放（代表「全排序」路线，benchmark 用标准库 sort.Ints）。
type InsertStep struct {
	Round int   `json:"round"`
	I     int   `json:"i"`
	J     int   `json:"j"`
	Key   int   `json:"key"`
	Seq   []int `json:"seq"`
	Cmp   int   `json:"cmp"`
}

// InsertionSortTrace 真实插入排序每轮移动，返回升序结果与逐步记录。
func InsertionSortTrace(a []int) ([]int, []InsertStep, int) {
	b := slices.Clone(a)
	cmp := 0
	var steps []InsertStep
	for i := 1; i < len(b); i++ {
		key := b[i]
		j := i - 1
		for j >= 0 {
			cmp++
			if b[j] <= key {
				break
			}
			b[j+1] = b[j]
			j--
		}
		b[j+1] = key
		steps = append(steps, InsertStep{
			Round: i, I: i, J: j, Key: key, Seq: slices.Clone(b), Cmp: cmp,
		})
	}
	return b, steps, cmp
}

// HeapStep 小根堆 Top-K 的逐元素回放。
type HeapStep struct {
	I       int    `json:"i"`
	Val     int    `json:"val"`
	Heap    []int  `json:"heap"`
	Action  string `json:"action"` // "push" / "skip" / "replace"
	Cmp     int    `json:"cmp"`
	Swapped int    `json:"swapped"`
}

// HeapTopKTrace 真实维护 K 槽小根堆，逐步记录每次入堆/替换/下沉。
func HeapTopKTrace(a []int, k int) ([]int, []HeapStep, int, int) {
	if k > len(a) {
		k = len(a)
	}
	h := make(intHeap, 0, k)
	cmp, swapped := 0, 0
	var steps []HeapStep
	for i, v := range a {
		action := "skip"
		if len(h) < k {
			heap.Push(&h, v)
			action = "push"
		} else {
			cmp++
			if v > h[0] {
				h[0] = v
				heap.Fix(&h, 0)
				swapped++
				action = "replace"
			}
		}
		steps = append(steps, HeapStep{
			I: i, Val: v, Heap: slices.Clone(h),
			Action: action, Cmp: cmp, Swapped: swapped,
		})
	}
	n := len(h)
	out := make([]int, n)
	for i := 0; i < n; i++ {
		out[n-1-i] = heap.Pop(&h).(int)
	}
	return out, steps, cmp, swapped
}

// CountStep 计数桶的逐元素累加回放。
type CountStep struct {
	I       int   `json:"i"`
	Val     int   `json:"val"`
	Buckets []int `json:"buckets"`
}

// CountTopKTrace 真实桶累加并返回降序 Top-K。
func CountTopKTrace(a []int, k int, maxVal int) ([]int, []CountStep) {
	cnt := make([]int, maxVal+1)
	var steps []CountStep
	for i, v := range a {
		cnt[v]++
		steps = append(steps, CountStep{
			I: i, Val: v, Buckets: slices.Clone(cnt),
		})
	}
	out := make([]int, 0, k)
	for v := maxVal; v >= 0 && len(out) < k; v-- {
		for c := 0; c < cnt[v] && len(out) < k; c++ {
			out = append(out, v)
		}
	}
	return out, steps
}
