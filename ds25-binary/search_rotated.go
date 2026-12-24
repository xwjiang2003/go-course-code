package ds25binary

// RotatedStep 记录旋转数组二分单轮判断。
type RotatedStep struct {
	Lo         int
	Hi         int
	Mid        int
	Val        int
	LeftSorted bool // 左半段是否有序
	Cmp        int
}

// SearchRotated 在无重复元素的旋转升序数组中查找 x，返回下标或 -1。
// 每轮左半有序的条件是 a[lo] <= a[mid]；据此决定保留哪一半。
func SearchRotated(a []int, x int) (int, []RotatedStep, int) {
	lo, hi := 0, len(a)-1
	cmp := 0
	var steps []RotatedStep
	for lo <= hi {
		mid := lo + (hi-lo)/2
		cmp++
		if a[mid] == x {
			steps = append(steps, RotatedStep{lo, hi, mid, a[mid], a[lo] <= a[mid], cmp})
			return mid, steps, cmp
		}
		leftSorted := a[lo] <= a[mid]
		steps = append(steps, RotatedStep{lo, hi, mid, a[mid], leftSorted, cmp})
		if leftSorted {
			if a[lo] <= x && x < a[mid] {
				hi = mid - 1
			} else {
				lo = mid + 1
			}
		} else {
			if a[mid] < x && x <= a[hi] {
				lo = mid + 1
			} else {
				hi = mid - 1
			}
		}
	}
	return -1, steps, cmp
}

// SearchRotatedWithDup 是允许重复值的版本；当 a[lo]==a[mid]==a[hi] 时
// 无法判断哪半有序，只能 lo++ 收缩一格，最坏退化到线性 O(n)。
func SearchRotatedWithDup(a []int, x int) (int, int) {
	lo, hi := 0, len(a)-1
	cmp := 0
	for lo <= hi {
		mid := lo + (hi-lo)/2
		cmp++
		if a[mid] == x {
			return mid, cmp
		}
		if a[lo] == a[mid] && a[mid] == a[hi] {
			lo++
			continue
		}
		if a[lo] <= a[mid] {
			if a[lo] <= x && x < a[mid] {
				hi = mid - 1
			} else {
				lo = mid + 1
			}
		} else {
			if a[mid] < x && x <= a[hi] {
				lo = mid + 1
			} else {
				hi = mid - 1
			}
		}
	}
	return -1, cmp
}
