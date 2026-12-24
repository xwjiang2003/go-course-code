package main

import (
	"fmt"
	"os"

	d "ds25-binary"
)

func main() {
	out, err := os.Create("probe_raw.txt")
	if err != nil {
		panic(err)
	}
	defer out.Close()
	p := func(format string, args ...any) {
		fmt.Fprintf(out, format+"\n", args...)
	}

	// 1) 重复值场景：常规写法 vs 左右边界
	dup := []int{1, 2, 2, 2, 3, 4}
	naiveIdx, naiveCmp := d.NaiveEqualIndex(dup, 2)
	lo, loCmp := d.LowerBound(dup, 2)
	hi, hiCmp := d.UpperBound(dup, 2)
	p("DUP naive=%d cmp=%d lower=%d cmp=%d upper=%d cmp=%d range=[%d,%d)",
		naiveIdx, naiveCmp, lo, loCmp, hi, hiCmp, lo, hi)
	lo4, _ := d.LowerBound(dup, 4)
	hi4, _ := d.UpperBound(dup, 4)
	lo5, _ := d.LowerBound(dup, 5)
	hi5, _ := d.UpperBound(dup, 5)
	p("DUP_EDGE lower(4)=%d upper(4)=%d lower(5)=%d upper(5)=%d", lo4, hi4, lo5, hi5)

	// 2) 经典数轴：左闭右闭 vs 左闭右开，逐轮
	classic := []int{2, 5, 8, 12, 16, 23, 38, 56, 72, 91, 105, 120}
	for _, x := range []int{16, 30} {
		idxC, stepsC, cmpC := d.BinarySearchClosed(classic, x)
		idxH, stepsH, cmpH := d.BinarySearchHalfOpen(classic, x)
		p("CLASSIC x=%d closed=%d cmp=%d halfopen=%d cmp=%d", x, idxC, cmpC, idxH, cmpH)
		for k, s := range stepsC {
			p("  CLOSED_ROUND %d lo=%d hi=%d mid=%d val=%d taken=%s next=[%d,%d] inv=%v",
				k+1, s.Lo, s.Hi, s.Mid, s.Val, s.Taken, s.NextLo, s.NextHi, s.InvHold)
		}
		for k, s := range stepsH {
			p("  HALF_ROUND %d lo=%d hi=%d mid=%d val=%d taken=%s next=[%d,%d) inv=%v",
				k+1, s.Lo, s.Hi, s.Mid, s.Val, s.Taken, s.NextLo, s.NextHi, s.InvHold)
		}
	}

	// 3) 不变量检验：f(i)=a[i]>=x, f(-1)=false, f(n)=true
	// 维护 [lo, hi) 满足 f(lo-1)==false 且 f(hi)==true，每轮检查。
	x := 16
	loI, hiI := 0, len(classic)
	f := func(i int) bool {
		if i < 0 {
			return false
		}
		if i >= len(classic) {
			return true
		}
		return classic[i] >= x
	}
	rounds, violations := 0, 0
	for loI < hiI {
		h := int(uint(loI+hiI) >> 1)
		if !f(h) {
			loI = h + 1
		} else {
			hiI = h
		}
		rounds++
		if f(loI-1) || !f(hiI) {
			violations++
		}
	}
	p("INVARIANT result=%d rounds=%d violations=%d", loI, rounds, violations)

	// 4) 旋转数组
	rot := []int{4, 5, 6, 7, 0, 1, 2}
	for _, target := range []int{0, 3, 7} {
		idx, steps, cmp := d.SearchRotated(rot, target)
		p("ROTATED x=%d idx=%d cmp=%d", target, idx, cmp)
		for k, s := range steps {
			p("  ROT_ROUND %d lo=%d hi=%d mid=%d val=%d leftSorted=%v",
				k+1, s.Lo, s.Hi, s.Mid, s.Val, s.LeftSorted)
		}
	}
	rotDup := []int{2, 2, 2, 2, 2, 3, 2}
	idxD, cmpD := d.SearchRotatedWithDup(rotDup, 3)
	p("ROTATED_DUP x=3 idx=%d cmp=%d", idxD, cmpD)

	// 5) mid 溢出对照（int32）
	naive32, safe32 := d.MidSumOverflow32(1_500_000_000, 2_000_000_000)
	p("MID32 l=1500000000 r=2000000000 naive=%d safe=%d", naive32, safe32)

	// 6) 线性 vs 二分比较次数（目标置于末尾，线性最坏；另测中间位）
	for _, n := range []int{1000, 100000, 10000000} {
		a := make([]int, n)
		for i := range a {
			a[i] = i * 2
		}
		last := a[n-1] // 线性需 n 次
		lc := 0
		for _, v := range a {
			lc++
			if v == last {
				break
			}
		}
		_, _, bc := d.BinarySearchHalfOpen(a, last)
		midVal := a[n/2]
		lm := 0
		for _, v := range a {
			lm++
			if v == midVal {
				break
			}
		}
		_, _, bm := d.BinarySearchHalfOpen(a, midVal)
		p("COUNT n=%d linear_last=%d binary_last=%d linear_mid=%d binary_mid=%d",
			n, lc, bc, lm, bm)
	}
}
