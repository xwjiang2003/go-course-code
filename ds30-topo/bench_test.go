package ds30

import (
	"fmt"
	"math/rand"
	"testing"
)

// opaque 阻止编译器把结果折叠成常量。
//
//go:noinline
func opaque(x int) int { return x }

// genDAG 生成严格 i<j 的确定性 DAG：保证不产生环，链骨架保证连通。
func genDAG(n, target int, seed int64) []Edge {
	r := rand.New(rand.NewSource(seed))
	edges := make([]Edge, 0, target)
	for i := 0; i < n-1; i++ {
		edges = append(edges, Edge{i, i + 1})
	}
	seen := make(map[Edge]bool, target)
	for _, e := range edges {
		seen[e] = true
	}
	for len(edges) < target && len(edges) < n*(n-1)/2 {
		u := r.Intn(n - 1)
		v := u + 1 + r.Intn(n-1-u)
		e := Edge{u, v}
		if !seen[e] {
			seen[e] = true
			edges = append(edges, e)
		}
	}
	return edges
}

func genCompleteDAG(n int) []Edge {
	edges := make([]Edge, 0, n*(n-1)/2)
	for u := 0; u < n; u++ {
		for v := u + 1; v < n; v++ {
			edges = append(edges, Edge{u, v})
		}
	}
	return edges
}

// NaiveScanOrder 每轮 O(n) 全扫找入度为 0 的节点，不维护队列。
//
//go:noinline
func NaiveScanOrder(n int, edges []Edge) []int {
	ind := Indegrees(n, edges)
	adj := BuildAdj(n, edges)
	done := make([]bool, n)
	order := make([]int, 0, n)
	for round := 0; round < n; round++ {
		picked := -1
		for i := 0; i < n; i++ {
			if !done[i] && ind[i] == 0 {
				picked = i
				break
			}
		}
		if picked < 0 {
			break
		}
		done[picked] = true
		order = append(order, picked)
		for _, v := range adj[picked] {
			ind[v]--
		}
	}
	return order
}

// 以下 core 函数均无 trace、同语义，避免把教学 trace 的分配算进算法对比。

//go:noinline
func kahnCore(n int, edges []Edge) int {
	return len(KahnOrder(n, edges))
}

//go:noinline
func dfsCore(n int, edges []Edge) int {
	return len(DFSTopoOrder(n, edges))
}

//go:noinline
func naiveCore(n int, edges []Edge) int {
	return len(NaiveScanOrder(n, edges))
}

func benchSparse(b *testing.B, n int, fn func(int, []Edge) int) {
	edges := genDAG(n, 3*n, 20261230)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		opaque(fn(n, edges))
	}
}

func benchDense(b *testing.B, n int, fn func(int, []Edge) int) {
	edges := genCompleteDAG(n)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		opaque(fn(n, edges))
	}
}

func BenchmarkKahnSparse1000(b *testing.B)   { benchSparse(b, 1000, kahnCore) }
func BenchmarkKahnSparse3000(b *testing.B)   { benchSparse(b, 3000, kahnCore) }
func BenchmarkKahnSparse10000(b *testing.B)  { benchSparse(b, 10000, kahnCore) }
func BenchmarkDFSSparse1000(b *testing.B)    { benchSparse(b, 1000, dfsCore) }
func BenchmarkDFSSparse3000(b *testing.B)    { benchSparse(b, 3000, dfsCore) }
func BenchmarkDFSSparse10000(b *testing.B)   { benchSparse(b, 10000, dfsCore) }
func BenchmarkNaiveSparse1000(b *testing.B)  { benchSparse(b, 1000, naiveCore) }
func BenchmarkNaiveSparse3000(b *testing.B)  { benchSparse(b, 3000, naiveCore) }
func BenchmarkNaiveSparse10000(b *testing.B) { benchSparse(b, 10000, naiveCore) }

func BenchmarkKahnDense100(b *testing.B)   { benchDense(b, 100, kahnCore) }
func BenchmarkKahnDense500(b *testing.B)   { benchDense(b, 500, kahnCore) }
func BenchmarkKahnDense1000(b *testing.B)  { benchDense(b, 1000, kahnCore) }
func BenchmarkDFSDense100(b *testing.B)    { benchDense(b, 100, dfsCore) }
func BenchmarkDFSDense500(b *testing.B)    { benchDense(b, 500, dfsCore) }
func BenchmarkDFSDense1000(b *testing.B)   { benchDense(b, 1000, dfsCore) }
func BenchmarkNaiveDense100(b *testing.B)  { benchDense(b, 100, naiveCore) }
func BenchmarkNaiveDense500(b *testing.B)  { benchDense(b, 500, naiveCore) }
func BenchmarkNaiveDense1000(b *testing.B) { benchDense(b, 1000, naiveCore) }

// 供 verify_test 使用的真实规模与边数输出。
func BenchShapeString() string {
	return fmt.Sprintf("sparse n=10000 m=%d dense n=1000 m=%d",
		len(genDAG(10000, 30000, 20261230)), len(genCompleteDAG(1000)))
}
