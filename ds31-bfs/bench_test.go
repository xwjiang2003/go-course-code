package ds31

import (
	"fmt"
	"testing"
)

// opaque 阻止编译器把结果折叠成常量。
//
//go:noinline
func opaque(x int) int { return x }

var all3 = All3Letters()

// genWords 从 17576 个 3 字母串中均匀取 n 个，并保证包含 hot 与 dig。
func genWords(n int) []string {
	out := make([]string, 0, n)
	step := len(all3) / n
	for i := 0; i < len(all3) && len(out) < n-2; i += step {
		out = append(out, all3[i])
	}
	out = append(out, DemoStart, DemoTarget)
	return out
}

//go:noinline
func pairCore(words []string) int {
	return PairBuild(words).Compares
}

//go:noinline
func wildCore(words []string) int {
	return WildcardBuild(words).Compares
}

func benchBuild(b *testing.B, n int, fn func([]string) int) {
	words := genWords(n)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		opaque(fn(words))
	}
}

func BenchmarkPairBuild200(b *testing.B)  { benchBuild(b, 200, pairCore) }
func BenchmarkPairBuild1000(b *testing.B) { benchBuild(b, 1000, pairCore) }
func BenchmarkPairBuild5000(b *testing.B) { benchBuild(b, 5000, pairCore) }
func BenchmarkWildBuild200(b *testing.B)  { benchBuild(b, 200, wildCore) }
func BenchmarkWildBuild1000(b *testing.B) { benchBuild(b, 1000, wildCore) }
func BenchmarkWildBuild5000(b *testing.B) { benchBuild(b, 5000, wildCore) }

// 搜索 benchmark 预先建好同一张图，只比较搜索本身，避免把建图成本混进去。
func benchSearch(b *testing.B, n int, fn func(Adj, string, string) int) {
	adj := WildcardBuild(genWords(n)).Adj
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		opaque(fn(adj, DemoStart, DemoTarget))
	}
}

func BenchmarkBFSearch2000(b *testing.B) { benchSearch(b, 2000, BFSOrderCore) }
func BenchmarkBiSearch2000(b *testing.B) { benchSearch(b, 2000, BiCore) }
func BenchmarkBFSearchAll(b *testing.B)  { benchSearch(b, len(all3), BFSOrderCore) }
func BenchmarkBiSearchAll(b *testing.B)  { benchSearch(b, len(all3), BiCore) }

// 供 verify_test 使用的真实规模字符串。
func BenchShapeString() string {
	return fmt.Sprintf("all3=%d sample=2000", len(all3))
}
