// Package heap 手写二叉堆 + Top-K 实测。
// 目的：把「父 ≥ 子」偏序、数组下标 2i+1/2i+2、上浮下沉、container/heap 五接口、
// Floyd 建堆 O(n) 全部用可复核的数字落地，不用规划稿估值。
package heap

// MinHeap 手写小顶堆：父 <= 子，堆顶最小。Comp 统计 Less 比较次数（口径：一次两个数比大小）。
// Data[0] 是堆顶；节点 i 的左右孩子是 2i+1 / 2i+2，父节点是 (i-1)/2。
type MinHeap struct {
	Data []int
	Comp int64
}

func (h *MinHeap) Len() int           { return len(h.Data) }
func (h *MinHeap) Less(i, j int) bool { h.Comp++; return h.Data[i] < h.Data[j] }
func (h *MinHeap) Swap(i, j int)      { h.Data[i], h.Data[j] = h.Data[j], h.Data[i] }
func (h *MinHeap) Top() int           { return h.Data[0] }

// Push / Pop 供 container/heap 调用；对外用 HeapPush / HeapPop 走完整上浮下沉。
func (h *MinHeap) Push(x any) { h.Data = append(h.Data, x.(int)) }
func (h *MinHeap) Pop() any {
	old := h.Data
	n := len(old)
	v := old[n-1]
	h.Data = old[:n-1]
	return v
}

// MaxHeap 手写大顶堆：父 >= 子，堆顶最大。用于对照「选反堆」的代价。
type MaxHeap struct {
	Data []int
	Comp int64
}

func (h *MaxHeap) Len() int           { return len(h.Data) }
func (h *MaxHeap) Less(i, j int) bool { h.Comp++; return h.Data[i] > h.Data[j] }
func (h *MaxHeap) Swap(i, j int)      { h.Data[i], h.Data[j] = h.Data[j], h.Data[i] }
func (h *MaxHeap) Top() int           { return h.Data[0] }
func (h *MaxHeap) Push(x any)         { h.Data = append(h.Data, x.(int)) }
func (h *MaxHeap) Pop() any {
	old := h.Data
	n := len(old)
	v := old[n-1]
	h.Data = old[:n-1]
	return v
}

// CheckMin 校验小顶堆性质：每个父节点 <= 两个孩子。
func CheckMin(data []int) bool {
	for i := 1; i < len(data); i++ {
		p := (i - 1) / 2
		if data[p] > data[i] {
			return false
		}
	}
	return true
}

// CheckMax 校验大顶堆性质：每个父节点 >= 两个孩子。
func CheckMax(data []int) bool {
	for i := 1; i < len(data); i++ {
		p := (i - 1) / 2
		if data[p] < data[i] {
			return false
		}
	}
	return true
}
