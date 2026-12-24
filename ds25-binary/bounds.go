package ds25binary

import "sort"

// LowerBound 返回第一个 a[i] >= x 的位置；若不存在返回 len(a)。
// 与 sort.Search 同构：不变量 f(lo-1)==false, f(hi)==true，其中 f(i)=a[i]>=x。
func LowerBound(a []int, x int) (int, int) {
	cmp := 0
	i := sort.Search(len(a), func(k int) bool {
		cmp++
		return a[k] >= x
	})
	return i, cmp
}

// UpperBound 返回第一个 a[i] > x 的位置；若不存在返回 len(a)。
func UpperBound(a []int, x int) (int, int) {
	cmp := 0
	i := sort.Search(len(a), func(k int) bool {
		cmp++
		return a[k] > x
	})
	return i, cmp
}

// EqualRange 返回等于 x 的左闭右开区间 [lo, hi)。
func EqualRange(a []int, x int) (int, int, int) {
	lo, c1 := LowerBound(a, x)
	hi, c2 := UpperBound(a, x)
	return lo, hi, c1 + c2
}

// NaiveEqualIndex 是常见错误写法：找到任意一个等于 x 的下标就返回。
// 在重复值场景下它不保证是第一个，也不保证是最后一个。
func NaiveEqualIndex(a []int, x int) (int, int) {
	cmp := 0
	lo, hi := 0, len(a)
	for lo < hi {
		mid := lo + (hi-lo)/2
		cmp++
		if a[mid] == x {
			return mid, cmp
		}
		if a[mid] < x {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return -1, cmp
}

// SearchGo 直接调用标准库 SearchInts，作为对照。
func SearchGo(a []int, x int) int {
	return sort.SearchInts(a, x)
}
