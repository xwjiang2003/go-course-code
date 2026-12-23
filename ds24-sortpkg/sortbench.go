package ds24

import (
	"cmp"
	"fmt"
	"math/rand"
	"slices"
	"sort"
	"strings"
)

type intSlice []int

func (s intSlice) Len() int           { return len(s) }
func (s intSlice) Less(i, j int) bool { return s[i] < s[j] }
func (s intSlice) Swap(i, j int)      { s[i], s[j] = s[j], s[i] }

// MakeRandom 生成确定性随机数据，供 probe 与 benchmark 共用。
func MakeRandom(n int, seed int64) []int {
	r := rand.New(rand.NewSource(seed))
	a := make([]int, n)
	for i := range a {
		a[i] = r.Int()
	}
	return a
}

// MakePairs 生成 n 个带原始编号的键，key 只有 keys 种，用于稳定性观察。
func MakePairs(n, keys int) []Pair {
	a := make([]Pair, n)
	for i := range a {
		a[i] = Pair{Key: i % keys, ID: i}
	}
	return a
}

// Probe 输出讲稿引用的全部实测数字（比较次数、稳定性逆序对）。
func Probe() string {
	var b strings.Builder
	const n = 2000
	base := MakeRandom(n, 42)

	fmt.Fprintf(&b, "n=%d  (random seed=42)\n\n", n)
	fmt.Fprintf(&b, "[compare counts on same pdqsort engine]\n")

	c1 := 0
	a := append([]int(nil), base...)
	sort.Slice(a, func(i, j int) bool { c1++; return a[i] < a[j] })
	fmt.Fprintf(&b, "  SortSlice          cmp=%8d\n", c1)

	c2 := 0
	a = append([]int(nil), base...)
	sort.Sort(&countingInterface{data: a, cmp: &c2})
	fmt.Fprintf(&b, "  SortInterface      cmp=%8d\n", c2)

	c3 := 0
	a = append([]int(nil), base...)
	slices.SortFunc(a, func(x, y int) int { c3++; return cmp.Compare(x, y) })
	fmt.Fprintf(&b, "  SlicesSortFunc     cmp=%8d\n", c3)

	c4 := 0
	a = append([]int(nil), base...)
	sort.Stable(&countingInterface{data: a, cmp: &c4})
	fmt.Fprintf(&b, "  SortStable         cmp=%8d\n", c4)

	// 教学版归并 / 堆排（带标签卡，n=2000 的 Pair 同键分布）
	pairs := MakePairs(n, 10)
	mc, mw := MergeSortStable(append([]Pair(nil), pairs...))
	fmt.Fprintf(&b, "  MergeSortStable    cmp=%8d write=%8d\n", mc, mw)
	hc, hs := HeapSortPairs(append([]Pair(nil), pairs...))
	fmt.Fprintf(&b, "  HeapSortPairs      cmp=%8d swap=%8d\n", hc, hs)

	fmt.Fprintf(&b, "\n[stability: %d Pair items, %d distinct keys, ID inversions among equal keys]\n", n, 10)
	check := func(name string, p []Pair, inv int) {
		fmt.Fprintf(&b, "  %-22s inv=%6d sorted=%v\n", name, inv, slices.IsSortedFunc(p, func(x, y Pair) int {
			return cmp.Compare(x.Key, y.Key)
		}))
	}
	p := MakePairs(n, 10)
	sort.Slice(p, func(i, j int) bool { return p[i].Key < p[j].Key })
	check("sort.Slice", p, InversionsAmongEqual(p))

	p = MakePairs(n, 10)
	sort.SliceStable(p, func(i, j int) bool { return p[i].Key < p[j].Key })
	check("sort.SliceStable", p, InversionsAmongEqual(p))

	p = MakePairs(n, 10)
	sort.Stable(byKey(p))
	check("sort.Stable", p, InversionsAmongEqual(p))

	p = MakePairs(n, 10)
	slices.SortStableFunc(p, func(x, y Pair) int { return cmp.Compare(x.Key, y.Key) })
	check("slices.SortStableFunc", p, InversionsAmongEqual(p))

	p = MakePairs(n, 10)
	_, _ = MergeSortStable(p)
	check("MergeSortStable", p, InversionsAmongEqual(p))

	p = MakePairs(n, 10)
	_, _ = HeapSortPairs(p)
	check("HeapSortPairs", p, InversionsAmongEqual(p))

	return b.String()
}

type countingInterface struct {
	data []int
	cmp  *int
}

func (c *countingInterface) Len() int { return len(c.data) }
func (c *countingInterface) Less(i, j int) bool {
	*c.cmp++
	return c.data[i] < c.data[j]
}
func (c *countingInterface) Swap(i, j int) { c.data[i], c.data[j] = c.data[j], c.data[i] }

type byKey []Pair

func (p byKey) Len() int           { return len(p) }
func (p byKey) Less(i, j int) bool { return p[i].Key < p[j].Key }
func (p byKey) Swap(i, j int)      { p[i], p[j] = p[j], p[i] }
