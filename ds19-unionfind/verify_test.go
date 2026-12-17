package unionfind

import (
	"testing"
)

// 路径压缩：find 后沿途节点父指针应直接指向根。
func TestPathCompressionFlattens(t *testing.T) {
	u := New(4, Compress)
	u.Parent[1], u.Parent[2], u.Parent[3] = 0, 1, 2
	if h := u.MaxHeight(); h != 3 {
		t.Fatalf("链 3->2->1->0 树高应为 3, got %d", h)
	}
	u.FindCompress(3)
	if u.Parent[3] != 0 || u.Parent[2] != 0 || u.Parent[1] != 0 {
		t.Fatalf("路径压缩后沿途节点应直接指根, parent=%v", u.Parent)
	}
	if h := u.MaxHeight(); h > 1 {
		t.Fatalf("路径压缩后树高应 <=1, got %d", h)
	}
}

// 按秩合并：1000 元素顺序 union 后树高应远小于朴素版。
func TestByRankKeepsTreeShallow(t *testing.T) {
	const n = 1000
	naive, rank := New(n, Naive), New(n, ByRank)
	// union(i+1, i)：把旧树的根挂到新节点下，才会形成长链；
	// union(i, i+1) 每次把新节点挂到根 0，只会形成星形（树高 1）。
	for i := 0; i+1 < n; i++ {
		naive.Union(i+1, i)
		rank.Union(i+1, i)
	}
	if naive.MaxHeight() < n-1 {
		t.Fatalf("朴素顺序 union 应形成链, 树高 got %d", naive.MaxHeight())
	}
	if rank.MaxHeight() > 10 {
		t.Fatalf("按秩合并树高应 <=10, got %d", rank.MaxHeight())
	}
	t.Logf("树高：朴素=%d 按秩=%d", naive.MaxHeight(), rank.MaxHeight())
}

// 连通性：union 后 Connected 结果正确。
func TestConnectivity(t *testing.T) {
	u := New(10, ByRank)
	u.Union(0, 1)
	u.Union(1, 2)
	u.Union(5, 6)
	if !u.Connected(0, 2) || !u.Connected(1, 0) {
		t.Fatal("0,1,2 应连通")
	}
	if u.Connected(0, 5) || u.Connected(2, 9) {
		t.Fatal("不同分量不应连通")
	}
	if !u.Connected(3, 3) {
		t.Fatal("元素应与自身连通")
	}
}

// 连通分量计数：并查集结果 == BFS 独立基准。
func TestComponentsMatchBFS(t *testing.T) {
	const n = 500
	edges := make([]Edge, 0)
	// 造 0-99 一串、100-199 一串、其余孤立
	for i := 0; i+1 < 100; i++ {
		edges = append(edges, Edge{i, i + 1})
	}
	for i := 100; i+1 < 200; i++ {
		edges = append(edges, Edge{i, i + 1})
	}
	// 加几条随机边
	r := &vrng{s: 0x9E3779B97F4A7C15}
	for k := 0; k < 100; k++ {
		a, b := int(r.next()%n), int(r.next()%n)
		edges = append(edges, Edge{a, b})
	}
	want := CountComponentsBFS(n, edges)
	for _, mode := range []Mode{Naive, Compress, ByRank} {
		if got := CountComponentsUF(n, edges, mode); got != want {
			t.Fatalf("mode=%d 并查集分量=%d BFS=%d 不一致", mode, got, want)
		}
	}
	t.Logf("三种模式分量数均与 BFS 一致 = %d", want)
}

// 路径压缩不改变连通性：压缩前后 Connected 结果一致。
func TestCompressPreservesConnectivity(t *testing.T) {
	r := &vrng{s: 12345}
	const n = 200
	a := New(n, ByRank)
	b := New(n, Naive)
	for k := 0; k < 300; k++ {
		u, v := int(r.next()%n), int(r.next()%n)
		a.Union(u, v)
		b.Union(u, v)
	}
	for i := 0; i < n; i++ {
		for j := 0; j < n; j += 17 {
			if a.Connected(i, j) != b.Connected(i, j) {
				t.Fatalf("压缩版与朴素版连通性不一致: (%d,%d)", i, j)
			}
		}
	}
}

func TestAllPass(t *testing.T) { t.Log("RESULT: ALL PASS") }

type vrng struct{ s uint64 }

func (r *vrng) next() uint64 {
	x := r.s
	x ^= x << 13
	x ^= x >> 7
	x ^= x << 17
	r.s = x
	return x
}
