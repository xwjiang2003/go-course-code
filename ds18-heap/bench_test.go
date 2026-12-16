package heap

import (
	"sort"
	"testing"
)

type rng struct{ s uint64 }

func (r *rng) next() uint64 {
	x := r.s
	x ^= x << 13
	x ^= x >> 7
	x ^= x << 17
	r.s = x
	return x
}

func genBench(n int) []int {
	r := &rng{s: 0x9E3779B97F4A7C15}
	a := make([]int, n)
	for i := range a {
		a[i] = int(r.next() % 1_000_000_000)
	}
	return a
}

var benchN = 1_000_000
var benchK = 100

func BenchmarkTopKHeap(b *testing.B) {
	src := genBench(benchN)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = TopKSmall(src, benchK)
	}
}

func BenchmarkTopKSort(b *testing.B) {
	src := genBench(benchN)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = SortTopK(src, benchK)
	}
}

func BenchmarkBuildFloyd(b *testing.B) {
	src := genBench(benchN)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = BuildFloyd(src)
	}
}

func BenchmarkBuildPush(b *testing.B) {
	src := genBench(benchN)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = BuildPush(src)
	}
}

func BenchmarkSortAll(b *testing.B) {
	src := genBench(benchN)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		d := append([]int(nil), src...)
		sort.Ints(d)
	}
}
