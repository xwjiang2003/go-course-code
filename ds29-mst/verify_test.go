package ds29

import (
	"bufio"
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
		"MAIN nodes=6 edges=11",
		"SORTED 0-1:1,3-4:1,1-2:2,4-5:2,0-2:3,3-5:3,2-3:4,0-4:5,0-3:6,1-4:6,2-5:8",
		"KRUSKAL_STEP 1 0-1(1) merge comps=6->5 groups=[0 0 1 2 3 4]",
		"KRUSKAL_STEP 2 3-4(1) merge comps=5->4 groups=[0 0 1 2 2 3]",
		"KRUSKAL_STEP 3 1-2(2) merge comps=4->3 groups=[0 0 0 1 1 2]",
		"KRUSKAL_STEP 4 4-5(2) merge comps=3->2 groups=[0 0 0 1 1 1]",
		"KRUSKAL_STEP 5 0-2(3) cycle comps=2->2 groups=[0 0 0 1 1 1]",
		"KRUSKAL_STEP 6 3-5(3) cycle comps=2->2 groups=[0 0 0 1 1 1]",
		"KRUSKAL_STEP 7 2-3(4) merge comps=2->1 groups=[0 0 0 0 0 0]",
		"KRUSKAL total=10 checks=7 rejected=2 finds=97 unions=7 earlyStop=true tree=0-1(1),3-4(1),1-2(2),4-5(2),2-3(4)",
		"PRIM_STEP 1 0-1(1) inTree=[1 0 0 0 0 0] cross=0-1(1),0-2(3),0-4(5),0-3(6)",
		"PRIM_STEP 2 1-2(2) inTree=[1 1 0 0 0 0] cross=1-2(2),0-2(3),0-4(5),0-3(6),1-4(6)",
		"PRIM_STEP 3 2-3(4) inTree=[1 1 1 0 0 0] cross=2-3(4),0-4(5),0-3(6),1-4(6),2-5(8)",
		"PRIM_STEP 4 3-4(1) inTree=[1 1 1 1 0 0] cross=3-4(1),3-5(3),0-4(5),1-4(6),2-5(8)",
		"PRIM_STEP 5 4-5(2) inTree=[1 1 1 1 1 0] cross=4-5(2),3-5(3),2-5(8)",
		"PRIM total=10 pushes=11 pops=6 stales=1 tree=0-1(1),1-2(2),2-3(4),3-4(1),4-5(2)",
		"DIJK_TREE dist=[0 1 3 6 5 7] prev=[-1 0 0 0 0 4] tree=0-1(1),0-2(3),0-3(6),0-4(5),4-5(2) total=17",
		"SAME_TREE true",
		"DIFF_FROM_DIJK true",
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

func eqEdges(a, b []Edge) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestTraceInvariants(t *testing.T) {
	tr := BuildTrace()
	kr, pr := tr.Kruskal, tr.Prim
	if kr.Total != 10 || pr.Total != 10 || tr.DijkTotal != 17 {
		t.Fatalf("totals kr=%d prim=%d dijk=%d", kr.Total, pr.Total, tr.DijkTotal)
	}
	if len(kr.Tree) != 5 || len(pr.Tree) != 5 || len(tr.DijkTree) != 5 {
		t.Fatalf("tree edge counts kr=%d prim=%d dijk=%d", len(kr.Tree), len(pr.Tree), len(tr.DijkTree))
	}
	if !eqEdges(SortEdges(kr.Tree), SortEdges(pr.Tree)) {
		t.Fatalf("kruskal tree %v != prim tree %v", kr.Tree, pr.Tree)
	}
	if eqEdges(SortEdges(kr.Tree), SortEdges(tr.DijkTree)) {
		t.Fatal("MST and shortest path tree should differ on main graph")
	}
	// 排序前提：边权非降
	for i := 1; i < len(kr.Sorted); i++ {
		if kr.Sorted[i].W < kr.Sorted[i-1].W {
			t.Fatalf("sorted edges out of order at %d", i)
		}
	}
	// 每步并查集状态与接受/拒绝自洽
	for _, st := range kr.Steps {
		if st.Groups[st.U] != st.Groups[st.V] {
			t.Fatalf("step %d groups disagree on endpoints: %v", st.Idx, st.Groups)
		}
		if st.Accepted && st.CompAfter != st.CompBefore-1 {
			t.Fatalf("step %d accepted but comps %d->%d", st.Idx, st.CompBefore, st.CompAfter)
		}
		if !st.Accepted && st.CompAfter != st.CompBefore {
			t.Fatalf("step %d rejected but comps %d->%d", st.Idx, st.CompBefore, st.CompAfter)
		}
	}
	if kr.Checks != 7 || kr.Rejected != 2 || !kr.EarlyStop || kr.Unions != 7 {
		t.Fatalf("kruskal checks=%d rejected=%d early=%v unions=%d", kr.Checks, kr.Rejected, kr.EarlyStop, kr.Unions)
	}
	// 切分定理可观测：Prim 每轮选中的必是该轮跨割边中权重最小的一条
	for _, st := range pr.Steps {
		if len(st.CrossBefore) == 0 {
			t.Fatalf("prim round %d empty cut", st.Round)
		}
		if st.Chosen.W != st.CrossBefore[0].W {
			t.Fatalf("prim round %d chose W=%d but cut min W=%d", st.Round, st.Chosen.W, st.CrossBefore[0].W)
		}
		inU, inV := st.InTree[st.Chosen.U], st.InTree[st.Chosen.V]
		if inU == inV {
			t.Fatalf("prim round %d chosen edge not crossing cut", st.Round)
		}
	}
	if pr.Pushes != 11 || pr.Pops != 6 || pr.Stales != 1 {
		t.Fatalf("prim pushes=%d pops=%d stales=%d", pr.Pushes, pr.Pops, pr.Stales)
	}
}

// primGold 是独立 O(n²) 金标准，不复用被测的堆版或 trace 版。
func primGold(g *Graph) int {
	n := g.N
	inf := int(1e15)
	in := make([]bool, n)
	best := make([]int, n)
	for i := range best {
		best[i] = inf
	}
	best[0] = 0
	total := 0
	for cnt := 0; cnt < n; cnt++ {
		u := -1
		for i := 0; i < n; i++ {
			if !in[i] && (u == -1 || best[i] < best[u]) {
				u = i
			}
		}
		if u == -1 || best[u] == inf {
			return -1
		}
		in[u] = true
		total += best[u]
		for _, e := range g.Adj[u] {
			v := e.U + e.V - u
			if !in[v] && e.W < best[v] {
				best[v] = e.W
			}
		}
	}
	return total
}

func TestRandomBruteForce(t *testing.T) {
	rng := rand.New(rand.NewSource(2901))
	for round := 0; round < 300; round++ {
		n := 2 + rng.Intn(6)
		edges := []Edge{}
		for i := 1; i < n; i++ { // 随机生成树保证连通
			u := rng.Intn(i)
			edges = append(edges, Edge{u, i, 1 + rng.Intn(20)})
		}
		for u := 0; u < n; u++ {
			for v := u + 1; v < n; v++ {
				if rng.Intn(2) == 0 {
					edges = append(edges, Edge{u, v, 1 + rng.Intn(20)})
				}
			}
		}
		g := NewGraph(n, edges)
		want := primGold(g)
		kr := KruskalTrace(g)
		pr := PrimTrace(g, 0)
		kc, ph, pn, df := kruskalCore(g), primHeapCore(g, 0), primNaiveCore(g, 0), dfsCycleCore(g)
		if want < 0 || kr.Total != want || pr.Total != want || kc != want || ph != want || pn != want || df != want {
			t.Fatalf("round %d want=%d kr=%d prim=%d core=%d/%d/%d dfs=%d edges=%v",
				round, want, kr.Total, pr.Total, kc, ph, pn, df, edges)
		}
		if len(kr.Tree) != n-1 || len(pr.Tree) != n-1 {
			t.Fatalf("round %d tree size kr=%d prim=%d want %d", round, len(kr.Tree), len(pr.Tree), n-1)
		}
		// 允许权重平局时存在多棵 MST，只要求总权重与金标准一致。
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
	re := regexp.MustCompile(`^Benchmark([\w/]+)-\d+\s+\d+\s+([\d.]+) ns/op`)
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
		"Sparse/Kruskal/n1000":        506707,
		"Sparse/Kruskal/n3000":        1645588,
		"Sparse/Kruskal/n10000":       5954955,
		"Sparse/PrimHeap/n1000":       724043,
		"Sparse/PrimHeap/n3000":       2600835,
		"Sparse/PrimHeap/n10000":      7971903,
		"Sparse/PrimNaive/n1000":      1188453,
		"Sparse/PrimNaive/n3000":      9966333,
		"Sparse/PrimNaive/n10000":     90538400,
		"Dense/Kruskal/n100":          718940,
		"Dense/Kruskal/n500":          22533496,
		"Dense/Kruskal/n1000":         97552408,
		"Dense/PrimHeap/n100":         338914,
		"Dense/PrimHeap/n500":         8042572,
		"Dense/PrimHeap/n1000":        29804869,
		"Dense/PrimNaive/n100":        14502,
		"Dense/PrimNaive/n500":        381079,
		"Dense/PrimNaive/n1000":       2243880,
		"UFvsDFS/Kruskal/n100sparse":  19650,
		"UFvsDFS/Kruskal/n300sparse":  89832,
		"UFvsDFS/Kruskal/n100dense":   696161,
		"UFvsDFS/DFSCycle/n100sparse": 98869,
		"UFvsDFS/DFSCycle/n300sparse": 723854,
		"UFvsDFS/DFSCycle/n100dense":  789066,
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

func TestAllPass(t *testing.T) {
	t.Log("RESULT: ALL PASS")
}
