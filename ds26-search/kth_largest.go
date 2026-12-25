package ds26

import "slices"

// KthLargest 返回第 k 大（1-based），三路切分快选，平均 O(n)、最坏 O(n²)。
func KthLargest(a []int, k int) (int, bool) {
	if k <= 0 || k > len(a) {
		return 0, false
	}
	b := slices.Clone(a)
	lo, hi := 0, len(b)-1
	for lo < hi {
		pivot := b[lo+(hi-lo)/2]
		lt, i, gt := lo, lo, hi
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
			return pivot, true
		}
	}
	return b[lo], true
}

// SelectStep 快选单轮分区记录，供可视化逐帧回放。
type SelectStep struct {
	Round  int    `json:"round"`
	Lo     int    `json:"lo"`     // 本轮分区区间起点
	Hi     int    `json:"hi"`     // 本轮分区区间终点
	NextLo int    `json:"nextLo"` // 收缩后区间起点
	NextHi int    `json:"nextHi"` // 收缩后区间终点
	Pivot  int    `json:"pivot"`
	Lt     int    `json:"lt"`
	Gt     int    `json:"gt"`
	Seq    []int  `json:"seq"`
	Taken  string `json:"taken"` // "left" / "right" / "hit"
}

// QuickSelectTrace 带逐轮分区记录的快选，返回第 k 大与真实步骤。
func QuickSelectTrace(a []int, k int) (int, []SelectStep) {
	b := slices.Clone(a)
	lo, hi, round := 0, len(b)-1, 0
	var steps []SelectStep
	for lo < hi {
		round++
		curLo, curHi := lo, hi
		pivot := b[lo+(hi-lo)/2]
		lt, i, gt := lo, lo, hi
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
		snap := slices.Clone(b)
		taken := "hit"
		switch {
		case k-1 < lt:
			hi = lt - 1
			taken = "left"
		case k-1 > gt:
			lo = gt + 1
			taken = "right"
		}
		steps = append(steps, SelectStep{
			Round: round, Lo: curLo, Hi: curHi, NextLo: lo, NextHi: hi,
			Pivot: pivot, Lt: lt, Gt: gt, Seq: snap, Taken: taken,
		})
		if taken == "hit" {
			return pivot, steps
		}
	}
	return b[lo], steps
}
