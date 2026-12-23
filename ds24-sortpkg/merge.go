package ds24

// Pair 是带原始编号的键，用来观察排序是否稳定。
type Pair struct {
	Key int
	ID  int
}

// MergeSortStable 是教学版自顶向下归并排序：相等时取左半边，因此稳定。
// 返回比较次数与写入次数（一次写入视为一次 swap 计量）。
func MergeSortStable(a []Pair) (cmps, writes int) {
	n := len(a)
	if n <= 1 {
		return 0, 0
	}
	buf := make([]Pair, n)
	sortRange(a, buf, 0, n, &cmps, &writes)
	return cmps, writes
}

func sortRange(a, buf []Pair, lo, hi int, cmps, writes *int) {
	if hi-lo <= 1 {
		return
	}
	mid := lo + (hi-lo)/2
	sortRange(a, buf, lo, mid, cmps, writes)
	sortRange(a, buf, mid, hi, cmps, writes)
	i, j, k := lo, mid, lo
	for i < mid && j < hi {
		*cmps++
		if a[i].Key <= a[j].Key { // 相等取左 → 保持原相对顺序
			buf[k] = a[i]
			i++
		} else {
			buf[k] = a[j]
			j++
		}
		*writes++
		k++
	}
	for i < mid {
		buf[k] = a[i]
		i++
		k++
		*writes++
	}
	for j < hi {
		buf[k] = a[j]
		j++
		k++
		*writes++
	}
	copy(a[lo:hi], buf[lo:hi])
}

// HeapSortPairs 是原地堆排序（大顶堆 + 堆顶换末尾 + siftDown），不稳定。
// 返回比较次数与交换次数。
func HeapSortPairs(a []Pair) (cmps, swaps int) {
	n := len(a)
	for i := n/2 - 1; i >= 0; i-- {
		cmps, swaps = siftDownPairs(a, i, n, cmps, swaps)
	}
	for end := n - 1; end > 0; end-- {
		a[0], a[end] = a[end], a[0]
		swaps++
		cmps, swaps = siftDownPairs(a, 0, end, cmps, swaps)
	}
	return cmps, swaps
}

func siftDownPairs(a []Pair, root, end int, cmps, swaps int) (int, int) {
	for {
		child := 2*root + 1
		if child >= end {
			return cmps, swaps
		}
		if child+1 < end {
			cmps++
			if a[child].Key < a[child+1].Key {
				child++
			}
		}
		cmps++
		if a[root].Key >= a[child].Key {
			return cmps, swaps
		}
		a[root], a[child] = a[child], a[root]
		swaps++
		root = child
	}
}

// InversionsAmongEqual 统计相同 Key 的组内 ID 逆序对数（0 表示稳定）。
func InversionsAmongEqual(a []Pair) int {
	inv := 0
	for i := 0; i < len(a); i++ {
		for j := i + 1; j < len(a); j++ {
			if a[i].Key == a[j].Key && a[i].ID > a[j].ID {
				inv++
			}
		}
	}
	return inv
}
