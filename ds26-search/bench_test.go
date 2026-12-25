package ds26

import (
	"fmt"
	"math/rand"
	"testing"
)

var sink int

//go:noinline
func opaque(x int) int { return x }

func makeData(n, maxVal int) []int {
	rng := rand.New(rand.NewSource(int64(n*31 + maxVal)))
	a := make([]int, n)
	for i := range a {
		a[i] = rng.Intn(maxVal)
	}
	return a
}

func benchTopK(b *testing.B, n, k, maxVal int) {
	a := makeData(n, maxVal)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		o := SortTopK(a, k)
		sink += o[0]
	}
}

func benchHeap(b *testing.B, n, k, maxVal int) {
	a := makeData(n, maxVal)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		o := HeapTopK(a, k)
		sink += o[0]
	}
}

func benchQuick(b *testing.B, n, k, maxVal int) {
	a := makeData(n, maxVal)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		o := QuickSelectTopK(a, k)
		sink += o[0]
	}
}

func benchCount(b *testing.B, n, k, maxVal int) {
	a := makeData(n, maxVal)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		o, err := CountTopK(a, k, maxVal)
		if err == nil {
			sink += o[0]
		} else {
			sink++
		}
	}
}

func BenchmarkTopK(b *testing.B) {
	for _, n := range []int{10000, 100000, 1000000} {
		for _, m := range []int{1000, 100000000} {
			tag := fmt.Sprintf("n%d_M%d", n, m)
			b.Run("Sort/"+tag, func(b *testing.B) { benchTopK(b, n, 10, m) })
			b.Run("Heap/"+tag, func(b *testing.B) { benchHeap(b, n, 10, m) })
			b.Run("Quick/"+tag, func(b *testing.B) { benchQuick(b, n, 10, m) })
			b.Run("Count/"+tag, func(b *testing.B) { benchCount(b, n, 10, m) })
		}
	}
}

func BenchmarkTwoSum(b *testing.B) {
	for _, n := range []int{1000, 10000, 100000} {
		a := makeData(n, 100000000)
		// 目标仅在最后两个元素上成立，避免命中即停造成不公平
		target := opaque(a[n-2] + a[n-1])
		b.Run(fmt.Sprintf("Naive/n%d", n), func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				x, y, _ := TwoSumNaive(a, target)
				sink += x + y
			}
		})
		b.Run(fmt.Sprintf("Map/n%d", n), func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				x, y, _ := TwoSumMap(a, target)
				sink += x + y
			}
		})
	}
}
