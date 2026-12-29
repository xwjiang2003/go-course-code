package ds29

import (
	"container/heap"
	"fmt"
	"math/rand"
	"testing"
)

// opaque 阻止编译器把结果折叠成常量。
//
//go:noinline
func opaque(x int) int { return x }

func genSparse(n int, seed int64) *Graph {
	r := rand.New(rand.NewSource(seed))
	edges := make([]Edge, 0, 3*n)
	for i := 0; i < n-1; i++ { // 链骨架保证连通
		edges = append(edges, Edge{i, i + 1, 1 + r.Intn(20)})
	}
	for len(edges) < 3*n {
		u := r.Intn(n - 1)
		v := u + 1 + r.Intn(n-1-u)
		edges = append(edges, Edge{u, v, 1 + r.Intn(20)})
	}
	return NewGraph(n, edges)
}

func genDense(n int, seed int64) *Graph {
	r := rand.New(rand.NewSource(seed))
	edges := make([]Edge, 0, n*(n-1)/2)
	for u := 0; u < n; u++ {
		for v := u + 1; v < n; v++ {
			edges = append(edges, Edge{u, v, 1 + r.Intn(20)})
		}
	}
	return NewGraph(n, edges)
}

// 以下 core 函数均无 trace、同语义，避免把教学 trace 的分配算进算法对比。

//go:noinline
func kruskalCore(g *Graph) int {
	sorted := SortEdges(g.Edges)
	uf := NewUF(g.N)
	total, cnt := 0, 0
	for _, e := range sorted {
		if uf.Union(e.U, e.V) {
			total += e.W
			cnt++
			if cnt == g.N-1 {
				break
			}
		}
	}
	return total
}

//go:noinline
func primHeapCore(g *Graph, src int) int {
	n := g.N
	inTree := make([]bool, n)
	inTree[src] = true
	h := &candHeap{}
	heap.Init(h)
	push := func(u int) {
		for _, e := range g.Adj[u] {
			v := e.U + e.V - u
			if !inTree[v] {
				heap.Push(h, candItem{e})
			}
		}
	}
	push(src)
	total, cnt := 0, 0
	for cnt < n-1 && h.Len() > 0 {
		e := heap.Pop(h).(candItem).E
		if inTree[e.U] && inTree[e.V] {
			continue
		}
		total += e.W
		cnt++
		added := e.V
		if inTree[e.V] {
			added = e.U
		}
		inTree[added] = true
		push(added)
	}
	return total
}

//go:noinline
func primNaiveCore(g *Graph, src int) int {
	n := g.N
	inf := int(1e15)
	inTree := make([]bool, n)
	best := make([]int, n)
	for i := range best {
		best[i] = inf
	}
	inTree[src] = true
	for _, e := range g.Adj[src] {
		v := e.U + e.V - src
		if e.W < best[v] {
			best[v] = e.W
		}
	}
	total := 0
	for cnt := 1; cnt < n; cnt++ {
		u := -1
		for i := 0; i < n; i++ {
			if !inTree[i] && (u == -1 || best[i] < best[u]) {
				u = i
			}
		}
		if u == -1 || best[u] == inf {
			break
		}
		inTree[u] = true
		total += best[u]
		for _, e := range g.Adj[u] {
			v := e.U + e.V - u
			if !inTree[v] && e.W < best[v] {
				best[v] = e.W
			}
		}
	}
	return total
}

// dfsCycleCore 是「每加一条边跑一次 DFS 判环」的朴素对照，展示为什么 Kruskal 必须用并查集。
//
//go:noinline
func dfsCycleCore(g *Graph) int {
	sorted := SortEdges(g.Edges)
	n := g.N
	adj := make([][]int, n)
	vis := make([]bool, n)
	var dfs func(u, parent int) bool
	dfs = func(u, parent int) bool {
		vis[u] = true
		for _, v := range adj[u] {
			if v == parent {
				continue
			}
			if vis[v] || dfs(v, u) {
				return true
			}
		}
		return false
	}
	total, cnt := 0, 0
	for _, e := range sorted {
		adj[e.U] = append(adj[e.U], e.V)
		adj[e.V] = append(adj[e.V], e.U)
		for i := range vis {
			vis[i] = false
		}
		cycle := false
		for i := 0; i < n && !cycle; i++ {
			if !vis[i] && dfs(i, -1) {
				cycle = true
			}
		}
		if cycle {
			adj[e.U] = adj[e.U][:len(adj[e.U])-1]
			adj[e.V] = adj[e.V][:len(adj[e.V])-1]
		} else {
			total += e.W
			cnt++
			if cnt == n-1 {
				break
			}
		}
	}
	return total
}

func runBench(b *testing.B, fn func() int, target int) {
	var sink int
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sink = fn()
	}
	sink = opaque(sink + target)
}

func BenchmarkSparse(b *testing.B) {
	for _, n := range []int{1000, 3000, 10000} {
		g := genSparse(n, int64(n)+29)
		target := opaque(g.N - 1)
		b.Run(fmt.Sprintf("Kruskal/n%d", n), func(b *testing.B) {
			runBench(b, func() int { return kruskalCore(g) }, target)
		})
		b.Run(fmt.Sprintf("PrimHeap/n%d", n), func(b *testing.B) {
			runBench(b, func() int { return primHeapCore(g, 0) }, target)
		})
		b.Run(fmt.Sprintf("PrimNaive/n%d", n), func(b *testing.B) {
			runBench(b, func() int { return primNaiveCore(g, 0) }, target)
		})
	}
}

func BenchmarkDense(b *testing.B) {
	for _, n := range []int{100, 500, 1000} {
		g := genDense(n, int64(n)+290)
		target := opaque(g.N - 1)
		b.Run(fmt.Sprintf("Kruskal/n%d", n), func(b *testing.B) {
			runBench(b, func() int { return kruskalCore(g) }, target)
		})
		b.Run(fmt.Sprintf("PrimHeap/n%d", n), func(b *testing.B) {
			runBench(b, func() int { return primHeapCore(g, 0) }, target)
		})
		b.Run(fmt.Sprintf("PrimNaive/n%d", n), func(b *testing.B) {
			runBench(b, func() int { return primNaiveCore(g, 0) }, target)
		})
	}
}

func BenchmarkUFvsDFS(b *testing.B) {
	cases := []struct {
		name string
		g    *Graph
	}{
		{"n100sparse", genSparse(100, 129)},
		{"n300sparse", genSparse(300, 329)},
		{"n100dense", genDense(100, 1290)},
	}
	for _, tc := range cases {
		g := tc.g
		target := opaque(g.N - 1)
		b.Run("Kruskal/"+tc.name, func(b *testing.B) {
			runBench(b, func() int { return kruskalCore(g) }, target)
		})
		b.Run("DFSCycle/"+tc.name, func(b *testing.B) {
			runBench(b, func() int { return dfsCycleCore(g) }, target)
		})
	}
}
