package quick

import (
	"math/rand"
	"sort"
	"testing"
)

const benchN = 2000

func genData(n int, kind string) []int {
	a := make([]int, n)
	switch kind {
	case "random":
		r := rand.New(rand.NewSource(23))
		for i := range a {
			a[i] = r.Intn(n)
		}
	case "sorted":
		for i := range a {
			a[i] = i
		}
	case "reverse":
		for i := range a {
			a[i] = n - 1 - i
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

// BenchmarkQuick 用同一组 n=2000 输入，测六种实现与 sort.Ints（Go 1.19+ pdqsort）的耗时。
func BenchmarkQuick(b *testing.B) {
	kinds := []string{"random", "sorted", "reverse", "equal", "few"}
	impls := []struct {
		name string
		fn   func([]int) Stats
	}{
		{"LomutoLast", QuickLomutoLast},
		{"LomutoMid", QuickLomutoMid},
		{"LomutoMedian3", QuickLomutoMedian3},
		{"HoareMid", QuickHoare},
		{"ThreeWayMid", Quick3Way},
		{"ShortSide", QuickShortSide},
	}
	for _, im := range impls {
		fn := im.fn
		for _, k := range kinds {
			base := genData(benchN, k)
			b.Run(im.name+"/"+k, func(b *testing.B) {
				for i := 0; i < b.N; i++ {
					a := append([]int(nil), base...)
					fn(a)
				}
			})
		}
	}
	for _, k := range kinds {
		base := genData(benchN, k)
		b.Run("SortInts/"+k, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				a := append([]int(nil), base...)
				sort.Ints(a)
			}
		})
	}
}
