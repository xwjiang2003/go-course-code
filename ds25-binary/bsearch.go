package ds25binary

// Step 记录二分查找单轮收缩状态，供教学回放与不变量断言使用。
// Lo/Hi 是本轮开始时的区间边界，NextLo/NextHi 是收缩后的边界。
type Step struct {
	Lo      int
	Hi      int
	Mid     int
	Val     int
	Cmp     int
	Taken   string // "left" / "right" / "hit"
	NextLo  int
	NextHi  int
	InvHold bool // 收缩后（若区间非空）不变量是否仍成立
}

// BinarySearchClosed 使用左闭右闭 [lo, hi] 查找 x，返回下标或 -1。
// 不变量：答案若存在必落在 [lo, hi] 内；每轮排除 mid 及其一侧。
func BinarySearchClosed(a []int, x int) (int, []Step, int) {
	lo, hi := 0, len(a)-1
	cmp := 0
	var steps []Step
	for lo <= hi {
		mid := lo + (hi-lo)/2
		cmp++
		if a[mid] == x {
			steps = append(steps, Step{lo, hi, mid, a[mid], cmp, "hit", lo, hi, true})
			return mid, steps, cmp
		}
		if a[mid] < x {
			nlo := mid + 1
			steps = append(steps, Step{lo, hi, mid, a[mid], cmp, "right", nlo, hi, nlo <= hi})
			lo = nlo
		} else {
			nhi := mid - 1
			steps = append(steps, Step{lo, hi, mid, a[mid], cmp, "left", lo, nhi, lo <= nhi+1})
			hi = nhi
		}
	}
	return -1, steps, cmp
}

// BinarySearchHalfOpen 使用左闭右开 [lo, hi) 查找 x，返回下标或 -1。
// 不变量：lo <= 答案 < hi（若存在）；每轮 mid 必在 [lo, hi) 内。
func BinarySearchHalfOpen(a []int, x int) (int, []Step, int) {
	lo, hi := 0, len(a)
	cmp := 0
	var steps []Step
	for lo < hi {
		mid := lo + (hi-lo)/2
		cmp++
		if a[mid] == x {
			steps = append(steps, Step{lo, hi, mid, a[mid], cmp, "hit", lo, hi, true})
			return mid, steps, cmp
		}
		if a[mid] < x {
			nlo := mid + 1
			steps = append(steps, Step{lo, hi, mid, a[mid], cmp, "right", nlo, hi, nlo <= hi})
			lo = nlo
		} else {
			steps = append(steps, Step{lo, hi, mid, a[mid], cmp, "left", lo, mid, lo <= mid})
			hi = mid
		}
	}
	return -1, steps, cmp
}

// MidSumOverflow32 演示 int32 下 (l+r)/2 的溢出，与 l+(r-l)/2 对照。
func MidSumOverflow32(l, r int32) (naive, safe int32) {
	return (l + r) / 2, l + (r-l)/2
}

// BinaryPos 是无 trace 记录的「第一个 >= x 的位置」，与 sort.SearchInts 同语义同轮数，
// 用于公平 benchmark（命中即停的写法在 target=a[n/2] 时只需 1 轮，不能代表 log n 代价）。
//
//go:noinline
func BinaryPos(a []int, x int) int {
	lo, hi := 0, len(a)
	for lo < hi {
		mid := lo + (hi-lo)/2
		if a[mid] < x {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}
