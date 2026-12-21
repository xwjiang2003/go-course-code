// probe 第 23 集实测：n=2000，五类数据 × 六种实现，输出比较/交换/最大递归深度。
package main

import (
	"fmt"
	"math/rand"
	"sort"

	quick "ds23-quick"
)

const N = 2000

func gen(kind string) []int {
	a := make([]int, N)
	switch kind {
	case "random":
		r := rand.New(rand.NewSource(23))
		for i := range a {
			a[i] = r.Intn(N)
		}
	case "sorted":
		for i := range a {
			a[i] = i
		}
	case "reverse":
		for i := range a {
			a[i] = N - 1 - i
		}
	case "equal":
		for i := range a {
			a[i] = 7
		}
	case "few":
		r := rand.New(rand.NewSource(24))
		for i := range a {
			a[i] = r.Intn(8)
		}
	}
	return a
}

func main() {
	fmt.Printf("n=%d  (n*(n-1)/2 = %d)\n\n", N, N*(N-1)/2)

	impls := []struct {
		name string
		fn   func([]int) quick.Stats
	}{
		{"LomutoLast", quick.QuickLomutoLast},
		{"LomutoMid", quick.QuickLomutoMid},
		{"LomutoMedian3", quick.QuickLomutoMedian3},
		{"HoareMid", quick.QuickHoare},
		{"ThreeWayMid", quick.Quick3Way},
		{"ShortSide", quick.QuickShortSide},
	}
	kinds := []string{"random", "sorted", "reverse", "equal", "few"}

	for _, k := range kinds {
		fmt.Printf("[%s]\n", k)
		for _, im := range impls {
			a := gen(k)
			st := im.fn(a)
			if !sort.IntsAreSorted(a) {
				panic(im.name + " " + k + " not sorted")
			}
			fmt.Printf("  %-14s cmp=%10d swap=%10d depth=%d\n",
				im.name, st.Cmp, st.Swap, st.MaxDepth)
		}
		fmt.Println()
	}

	// 标准库 sort.Ints（Go 1.19+ pdqsort）正确性对照
	for _, k := range kinds {
		a := gen(k)
		sort.Ints(a)
		fmt.Printf("sort.Ints %-8s sorted=%v\n", k, sort.IntsAreSorted(a))
	}
}
