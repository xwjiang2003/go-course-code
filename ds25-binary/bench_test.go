package ds25binary

import (
	"sort"
	"testing"
)

//go:noinline
func opaque(x int) int { return x }

func makeSorted(n int) []int {
	a := make([]int, n)
	for i := range a {
		a[i] = i * 2
	}
	return a
}

func BenchmarkSearch(b *testing.B) {
	for _, n := range []int{1000, 100000, 10000000} {
		a := makeSorted(n)
		target := opaque(a[n/2]) // 阻止常量 folding，线性平均情形约 n/2 次比较
		name := "n1000"
		if n == 100000 {
			name = "n100000"
		} else if n == 10000000 {
			name = "n10000000"
		}
		b.Run("Linear/"+name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				for _, v := range a {
					if v == target {
						break
					}
				}
			}
		})
		b.Run("BinaryPos/"+name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				_ = BinaryPos(a, target)
			}
		})
		b.Run("BinaryTrace/"+name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				_, _, _ = BinarySearchHalfOpen(a, target)
			}
		})
		b.Run("SortSearchInts/"+name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				_ = sort.SearchInts(a, target)
			}
		})
		b.Run("SortSearchClosure/"+name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				_ = sort.Search(len(a), func(k int) bool { return a[k] >= target })
			}
		})
		b.Run("LowerBound/"+name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				_, _ = LowerBound(a, target)
			}
		})
		b.Run("UpperBound/"+name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				_, _ = UpperBound(a, target)
			}
		})
	}
}
