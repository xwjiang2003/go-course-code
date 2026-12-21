// Package quick 第 23 集：快排的 partition 两种写法（Lomuto / Hoare）、pivot 选择与三路切分。
package quick

// Stats 记录一次排序中的比较次数、交换次数与最大递归深度（按进入函数的层数计）。
type Stats struct {
	Cmp      int
	Swap     int
	MaxDepth int
}

// QuickLomutoLast 以末尾元素 a[hi] 为 pivot 的 Lomuto 分区快排（标准教学写法）。
// 已排序输入下 pivot 永远是最大值 → 每次切出 (n-1, 0) → 退化成一条深度 n 的递归链。
func QuickLomutoLast(a []int) Stats {
	var st Stats
	quickLomutoLast(a, 0, len(a)-1, 1, &st)
	return st
}

func quickLomutoLast(a []int, lo, hi, depth int, st *Stats) {
	if depth > st.MaxDepth {
		st.MaxDepth = depth
	}
	if lo >= hi {
		return
	}
	p := PartitionLomuto(a, lo, hi, st)
	quickLomutoLast(a, lo, p-1, depth+1, st)
	quickLomutoLast(a, p+1, hi, depth+1, st)
}

// PartitionLomuto：pivot 取 a[hi]，i 指向「小于区」末尾，j 从 lo 扫到 hi-1。
// 扫描只走一趟，j 每前进一格做一次比较；a[j] < pivot 才把元素换到小于区。
func PartitionLomuto(a []int, lo, hi int, st *Stats) int {
	pivot := a[hi]
	i := lo - 1
	for j := lo; j < hi; j++ {
		st.Cmp++
		if a[j] < pivot {
			i++
			if i != j {
				a[i], a[j] = a[j], a[i]
				st.Swap++
			}
		}
	}
	i++
	if i != hi {
		a[i], a[hi] = a[hi], a[i]
		st.Swap++
	}
	return i
}

// QuickLomutoMid：把中间元素换到末尾当 pivot，再走 Lomuto。
func QuickLomutoMid(a []int) Stats {
	var st Stats
	quickLomutoMid(a, 0, len(a)-1, 1, &st)
	return st
}

func quickLomutoMid(a []int, lo, hi, depth int, st *Stats) {
	if depth > st.MaxDepth {
		st.MaxDepth = depth
	}
	if lo >= hi {
		return
	}
	mid := lo + (hi-lo)/2
	if mid != hi {
		a[mid], a[hi] = a[hi], a[mid]
		st.Swap++
	}
	p := PartitionLomuto(a, lo, hi, st)
	quickLomutoMid(a, lo, p-1, depth+1, st)
	quickLomutoMid(a, p+1, hi, depth+1, st)
}

// QuickLomutoMedian3：首 / 中 / 尾三数取中当 pivot，再走 Lomuto。
func QuickLomutoMedian3(a []int) Stats {
	var st Stats
	quickLomutoMedian3(a, 0, len(a)-1, 1, &st)
	return st
}

func quickLomutoMedian3(a []int, lo, hi, depth int, st *Stats) {
	if depth > st.MaxDepth {
		st.MaxDepth = depth
	}
	if lo >= hi {
		return
	}
	mid := lo + (hi-lo)/2
	median3ToHi(a, lo, mid, hi, st)
	p := PartitionLomuto(a, lo, hi, st)
	quickLomutoMedian3(a, lo, p-1, depth+1, st)
	quickLomutoMedian3(a, p+1, hi, depth+1, st)
}

// median3ToHi 把 a[lo]、a[mid]、a[hi] 的中位数放到 a[hi] 作 pivot。
func median3ToHi(a []int, lo, mid, hi int, st *Stats) {
	if a[mid] < a[lo] {
		a[lo], a[mid] = a[mid], a[lo]
		st.Swap++
	}
	if a[hi] < a[lo] {
		a[lo], a[hi] = a[hi], a[lo]
		st.Swap++
	}
	if a[hi] < a[mid] {
		a[mid], a[hi] = a[hi], a[mid]
		st.Swap++
	}
	// 现在 a[lo] <= a[mid] <= a[hi]，中位数在 mid：换到 hi 当 pivot
	if mid != hi {
		a[mid], a[hi] = a[hi], a[mid]
		st.Swap++
	}
}

// QuickHoare：Hoare 原版双向夹逼分区——左右两个指针往中间走，各找「该换」的元素，
// 碰到就交换，相遇即止。pivot 取区间中点的值（不是下标）。
func QuickHoare(a []int) Stats {
	var st Stats
	quickHoare(a, 0, len(a)-1, 1, &st)
	return st
}

func quickHoare(a []int, lo, hi, depth int, st *Stats) {
	if depth > st.MaxDepth {
		st.MaxDepth = depth
	}
	if lo >= hi {
		return
	}
	p := partitionHoare(a, lo, hi, st)
	quickHoare(a, lo, p, depth+1, st)
	quickHoare(a, p+1, hi, depth+1, st)
}

func partitionHoare(a []int, lo, hi int, st *Stats) int {
	pivot := a[lo+(hi-lo)/2]
	i, j := lo-1, hi+1
	for {
		for {
			i++
			st.Cmp++
			if a[i] >= pivot {
				break
			}
		}
		for {
			j--
			st.Cmp++
			if a[j] <= pivot {
				break
			}
		}
		if i >= j {
			return j
		}
		a[i], a[j] = a[j], a[i]
		st.Swap++
	}
}

// QuickShortSide：Lomuto 分区 +「先递归短边、长边改成循环」，把栈深度压到 O(log n)。
// 时间上仍然是普通快排，最坏输入照样平方级——它省的是栈，不是比较。
func QuickShortSide(a []int) Stats {
	var st Stats
	quickShortSide(a, 0, len(a)-1, 1, &st)
	return st
}

func quickShortSide(a []int, lo, hi, depth int, st *Stats) {
	if depth > st.MaxDepth {
		st.MaxDepth = depth
	}
	for lo < hi {
		p := PartitionLomuto(a, lo, hi, st)
		if p-lo < hi-p {
			quickShortSide(a, lo, p-1, depth+1, st)
			lo = p + 1
		} else {
			quickShortSide(a, p+1, hi, depth+1, st)
			hi = p - 1
		}
	}
}
