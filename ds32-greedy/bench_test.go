package ds32

import (
	"fmt"
	"math/rand"
	"testing"
)

// opaque 阻止编译器把结果折叠成常量。
//
//go:noinline
func opaque(x int) int { return x }

func genIntervals(n int, seed int64) []Interval {
	r := rand.New(rand.NewSource(seed))
	span := 4 * n
	out := make([]Interval, 0, n)
	for i := 0; i < n; i++ {
		s := r.Intn(span)
		e := s + 1 + r.Intn(max(2, span/8))
		out = append(out, Interval{Name: fmt.Sprintf("i%d", i), Start: s, End: e})
	}
	return out
}

func genFreqs(n int, seed int64) []int {
	r := rand.New(rand.NewSource(seed))
	out := make([]int, n)
	for i := range out {
		out[i] = 1 + r.Intn(1000)
	}
	return out
}

// 以下 core 函数同语义、无 trace，避免把教学快照的分配算进算法对比。

//go:noinline
func intervalGreedyCore(a []Interval) int {
	ev := SortByEnd(a)
	cnt := 0
	lastEnd := -1 << 30
	for _, e := range ev {
		if e.Start >= lastEnd {
			cnt++
			lastEnd = e.End
		}
	}
	return cnt
}

//go:noinline
func intervalDPCore(a []Interval) int {
	return IntervalDP(a)
}

//go:noinline
func huffHeapCore(freqs []int) int {
	return HuffmanHeapWPL(freqs)
}

//go:noinline
func huffLinearCore(freqs []int) int {
	return HuffmanLinear(freqs)
}

func benchInterval(b *testing.B, n int) {
	src := genIntervals(n, 20270102)
	b.ReportAllocs()
	b.ResetTimer()
	sink := 0
	for i := 0; i < b.N; i++ {
		sink += opaque(intervalGreedyCore(src))
	}
	_ = sink
}

func benchIntervalDP(b *testing.B, n int) {
	src := genIntervals(n, 20270102)
	b.ReportAllocs()
	b.ResetTimer()
	sink := 0
	for i := 0; i < b.N; i++ {
		sink += opaque(intervalDPCore(src))
	}
	_ = sink
}

func BenchmarkInterval(b *testing.B) {
	for _, n := range []int{20, 100, 500, 2000} {
		b.Run(fmt.Sprintf("Greedy_n%d", n), func(b *testing.B) { benchInterval(b, n) })
		b.Run(fmt.Sprintf("DP_n%d", n), func(b *testing.B) { benchIntervalDP(b, n) })
	}
}

func benchHuff(b *testing.B, n int, heapVer bool) {
	src := genFreqs(n, 20270102)
	b.ReportAllocs()
	b.ResetTimer()
	sink := 0
	for i := 0; i < b.N; i++ {
		if heapVer {
			sink += opaque(huffHeapCore(src))
		} else {
			sink += opaque(huffLinearCore(src))
		}
	}
	_ = sink
}

func BenchmarkHuffman(b *testing.B) {
	for _, n := range []int{100, 1000, 5000} {
		b.Run(fmt.Sprintf("Heap_n%d", n), func(b *testing.B) { benchHuff(b, n, true) })
		b.Run(fmt.Sprintf("Linear_n%d", n), func(b *testing.B) { benchHuff(b, n, false) })
	}
}
