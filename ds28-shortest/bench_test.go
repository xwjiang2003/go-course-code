package ds28

import (
	"container/heap"
	"fmt"
	"math/rand"
	"testing"
)

// opaque 阻止编译器把目标值折叠成常量。
//
//go:noinline
func opaque(x int) int { return x }

// genSparse 造一张连通的稀疏正权图：链保证可达，再补随机边到 m=3n。
func genSparse(n int) *Graph {
	r := rand.New(rand.NewSource(int64(n) + 28))
	edges := make([]Edge, 0, 3*n)
	for i := 0; i < n-1; i++ { // 连通骨架
		edges = append(edges, Edge{i, i + 1, 1 + r.Intn(20)})
	}
	for len(edges) < 3*n {
		u := r.Intn(n - 1)
		v := u + 1 + r.Intn(n-1-u)
		edges = append(edges, Edge{u, v, 1 + r.Intn(20)})
	}
	return NewGraph(n, edges)
}

// dijkstraNaiveCore 与 dijkstraHeapCore 都是无 trace、同语义的最短路，
// 避免把教学 trace 的分配开销算进算法对比。
//
//go:noinline
func dijkstraNaiveCore(g *Graph, src int) int {
	n := g.N
	dist := make([]int, n)
	for i := range dist {
		dist[i] = INF
	}
	dist[src] = 0
	locked := make([]bool, n)
	for round := 0; round < n; round++ {
		u, best := -1, INF
		for i := 0; i < n; i++ {
			if !locked[i] && dist[i] < best {
				best, u = dist[i], i
			}
		}
		if u == -1 {
			break
		}
		locked[u] = true
		for _, e := range g.Adj[u] {
			if cand := dist[u] + e.W; cand < dist[e.To] {
				dist[e.To] = cand
			}
		}
	}
	return dist[n-1]
}

//go:noinline
func dijkstraHeapCore(g *Graph, src int) int {
	n := g.N
	dist := make([]int, n)
	for i := range dist {
		dist[i] = INF
	}
	dist[src] = 0
	h := &ItemHeap{}
	heap.Init(h)
	heap.Push(h, Item{src, 0})
	for h.Len() > 0 {
		it := heap.Pop(h).(Item)
		if it.Dist > dist[it.Node] {
			continue
		}
		for _, e := range g.Adj[it.Node] {
			if cand := dist[it.Node] + e.W; cand < dist[e.To] {
				dist[e.To] = cand
				heap.Push(h, Item{e.To, cand})
			}
		}
	}
	return dist[n-1]
}

//go:noinline
func bellmanFordCore(g *Graph, src int) int {
	n := g.N
	dist := make([]int, n)
	for i := range dist {
		dist[i] = INF
	}
	dist[src] = 0
	for round := 0; round < n-1; round++ {
		changed := false
		for _, e := range g.Edges {
			if dist[e.From] == INF {
				continue
			}
			if cand := dist[e.From] + e.W; cand < dist[e.To] {
				dist[e.To] = cand
				changed = true
			}
		}
		if !changed {
			break
		}
	}
	return dist[n-1]
}

func BenchmarkDijkstra(b *testing.B) {
	for _, n := range []int{1000, 3000, 10000} {
		g := genSparse(n)
		target := opaque(g.N - 1)
		b.Run(fmt.Sprintf("Naive/n%d", n), func(b *testing.B) {
			var sink int
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				sink = dijkstraNaiveCore(g, 0)
			}
			sink = opaque(sink + target)
		})
		b.Run(fmt.Sprintf("Heap/n%d", n), func(b *testing.B) {
			var sink int
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				sink = dijkstraHeapCore(g, 0)
			}
			sink = opaque(sink + target)
		})
	}
}

func BenchmarkBF(b *testing.B) {
	for _, n := range []int{100, 1000, 3000} {
		g := genSparse(n)
		target := opaque(g.N - 1)
		b.Run(fmt.Sprintf("n%d", n), func(b *testing.B) {
			var sink int
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				sink = bellmanFordCore(g, 0)
			}
			sink = opaque(sink + target)
		})
	}
}
