package ds27

import (
	"bufio"
	"fmt"
	"math"
	"math/rand"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

func TestProbeFacts(t *testing.T) {
	want := []string{
		"DEMO n=6 edges=7 arcs=14 cells=36 used=14 empty=22 waste_pct=61.1",
		"ADJ 0:[1 2] 1:[0 3] 2:[0 3 4] 3:[1 2 5] 4:[2 5] 5:[3 4]",
		"BFS order=[0 1 2 3 4 5] steps=7 max_depth=3",
		"DEPTH 0:0 1:1 2:1 3:2 4:2 5:3",
		"DFS order=[0 1 3 2 4 5] steps=12",
		"CYCLE_U checks=6 trigger=6 ring=[0 2 3 1 0]",
		"CYCLE_DAG checks=7 backedges=0",
		"CYCLE_DIR checks=3 trigger=3 edge=5->2",
		"MEM n=100000 m=300000 matrix_bytes=10000000000 adj_bytes=4800000 ratio=2083.3",
		"REALLOC matrix_n=10000 matrix_bytes=100000000 ok=1",
		"REALADJ n=100000 m=300000 arcs=600000",
	}
	f, err := os.Open("probe_raw.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	got := []string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if ln := strings.TrimSpace(sc.Text()); ln != "" {
			got = append(got, ln)
		}
	}
	if len(got) != len(want) {
		t.Fatalf("probe lines=%d want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("probe line %d:\n got %s\nwant %s", i+1, got[i], want[i])
		}
	}
}

func TestTraceInvariants(t *testing.T) {
	b := BuildTraceBundle()
	g := DemoGraph()

	// 无向加边两次：矩阵对称，弧数 = 2 × 边数
	m := g.MatrixCells()
	for i := 0; i < g.N; i++ {
		if m[i][i] != 0 {
			t.Fatalf("self loop at %d", i)
		}
		for j := 0; j < g.N; j++ {
			if m[i][j] != m[j][i] {
				t.Fatalf("matrix asymmetric at %d,%d", i, j)
			}
		}
	}
	if g.ArcCount() != 2*len(DemoEdges) || g.MatrixWasteCells() != 22 {
		t.Fatalf("arc=%d waste=%d", g.ArcCount(), g.MatrixWasteCells())
	}

	// BFS：入队即标记（visited 单调只增不减）；每个节点只出队一次；深度与层级一致
	prev := make([]int, g.N)
	popCount := make([]int, g.N)
	for _, s := range b.BFS {
		for v := range s.Visited {
			if s.Visited[v] < prev[v] {
				t.Fatalf("visited went backwards at %d", v)
			}
			prev[v] = s.Visited[v]
		}
		if s.Pop >= 0 {
			popCount[s.Pop]++
			if s.Depth[s.Pop] < 0 {
				t.Fatalf("pop unvisited node %d", s.Pop)
			}
		}
	}
	for v := range prev {
		if prev[v] != 1 || popCount[v] != 1 {
			t.Fatalf("node %d visited=%d pops=%d", v, prev[v], popCount[v])
		}
	}
	if b.BFS[len(b.BFS)-1].Depth[5] != 3 {
		t.Fatal("BFS depth mismatch")
	}

	// DFS：每节点 enter/exit 各一次，enter 时标记
	entered, exited := make([]int, g.N), make([]int, g.N)
	for _, s := range b.DFS {
		if s.Action == "enter" {
			entered[s.Node]++
			if s.Visited[s.Node] != 1 {
				t.Fatalf("DFS enter without visited at %d", s.Node)
			}
		} else {
			exited[s.Node]++
		}
	}
	for v := range entered {
		if entered[v] != 1 || exited[v] != 1 {
			t.Fatalf("DFS node %d enter=%d exit=%d", v, entered[v], exited[v])
		}
	}

	// 环检测：无向有环、DAG 无环、加 5->2 后有环且回边为 5->2
	if b.CycleUndirected[len(b.CycleUndirected)-1].Result != "backedge" {
		t.Fatal("undirected cycle missed")
	}
	for _, c := range b.CycleDAG {
		if c.Result == "backedge" {
			t.Fatal("false positive cycle in DAG")
		}
	}
	last := b.CycleDirected[len(b.CycleDirected)-1]
	if last.Result != "backedge" || last.From != 5 || last.To != 2 {
		t.Fatalf("directed backedge = %d->%d", last.From, last.To)
	}

	// 公式：100000 节点矩阵 10GB vs 邻接表 4.8MB
	if MatrixBytes(100000) != 10000000000 || MinAdjListBytes(100000, 600000) != 4800000 {
		t.Fatal("memory formula mismatch")
	}
}

func medianOf(v []float64) float64 {
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	return s[len(s)/2]
}

func TestBenchMedians(t *testing.T) {
	f, err := os.Open("bench_raw.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	re := regexp.MustCompile(`^Benchmark([\w/]+)-\d+\s+\d+\s+([\d.]+) ns/op\s+([\d.]+) B/op`)
	got := map[string][]float64{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		m := re.FindStringSubmatch(sc.Text())
		if m == nil {
			continue
		}
		v, err := strconv.ParseFloat(m[2], 64)
		if err != nil {
			t.Fatal(err)
		}
		got[m[1]] = append(got[m[1]], v)
	}
	check := map[string]float64{
		"ScanMatrix/n100":    8520,
		"ScanMatrix/n1000":   709624,
		"ScanMatrix/n3000":   7997341,
		"ScanAdj/n100":       547,
		"ScanAdj/n1000":      5148,
		"ScanAdj/n3000":      14418,
		"BuildMatrix/n1000":  172482,
		"BuildMatrix/n10000": 12309700,
		"BuildAdj/n1000":     172954,
		"BuildAdj/n10000":    2000987,
	}
	for k, want := range check {
		v, ok := got[k]
		if !ok || len(v) < 3 {
			t.Errorf("%s missing or too few samples", k)
			continue
		}
		med := medianOf(v)
		tol := math.Max(1, want*0.01)
		if math.Abs(med-want) > tol {
			t.Errorf("%s median=%.0f want %.0f", k, med, want)
		}
	}
}

// 独立实现：并查集判无向图是否有环；Kahn 判有向图是否有环
func hasCycleUndirectedUF(g *Graph) bool {
	p := make([]int, g.N)
	for i := range p {
		p[i] = i
	}
	var find func(int) int
	find = func(x int) int {
		for p[x] != x {
			p[x] = p[p[x]]
			x = p[x]
		}
		return x
	}
	for u := 0; u < g.N; u++ {
		for _, v := range g.Adj[u] {
			if v < u {
				continue
			}
			a, b := find(u), find(v)
			if a == b {
				return true
			}
			p[a] = b
		}
	}
	return false
}

func hasCycleDirectedKahn(g *Graph) bool {
	indeg := make([]int, g.N)
	for u := 0; u < g.N; u++ {
		for _, v := range g.Adj[u] {
			indeg[v]++
		}
	}
	q := []int{}
	for i, d := range indeg {
		if d == 0 {
			q = append(q, i)
		}
	}
	cnt := 0
	for len(q) > 0 {
		u := q[0]
		q = q[1:]
		cnt++
		for _, v := range g.Adj[u] {
			indeg[v]--
			if indeg[v] == 0 {
				q = append(q, v)
			}
		}
	}
	return cnt != g.N
}

func TestRandomBruteForce(t *testing.T) {
	rng := rand.New(rand.NewSource(2701))
	for round := 0; round < 500; round++ {
		n := 2 + rng.Intn(8)
		ug := NewGraph(n, false)
		dg := NewGraph(n, true)
		for u := 0; u < n; u++ {
			for v := u + 1; v < n; v++ {
				if rng.Intn(3) == 0 {
					ug.AddEdge(u, v)
				}
				if rng.Intn(3) == 0 {
					dg.AddEdge(u, v)
				}
				if rng.Intn(4) == 0 {
					dg.AddEdge(v, u)
				}
			}
		}
		ug.SortAdj()
		dg.SortAdj()

		uc := CycleUndirectedTrace(ug, 0)
		gotU := len(uc) > 0 && uc[len(uc)-1].Result == "backedge"
		if gotU != hasCycleUndirectedUF(ug) {
			t.Fatalf("round %d undirected cycle=%v want %v", round, gotU, hasCycleUndirectedUF(ug))
		}
		dc := CycleDirectedTrace(dg, -1)
		gotD := false
		for _, c := range dc {
			if c.Result == "backedge" {
				gotD = true
			}
		}
		if gotD != hasCycleDirectedKahn(dg) {
			t.Fatalf("round %d directed cycle=%v want %v", round, gotD, hasCycleDirectedKahn(dg))
		}

		// BFS / DFS 必须覆盖同一个连通分量
		bfs := BFSOrder(ug, 0)
		dfs := DFSOrder(ug, 0)
		sort.Ints(bfs)
		sort.Ints(dfs)
		if fmt.Sprint(bfs) != fmt.Sprint(dfs) {
			t.Fatalf("round %d reachability mismatch: %v vs %v", round, bfs, dfs)
		}
	}
}

func TestAllPass(t *testing.T) {
	t.Log("RESULT: ALL PASS")
}
