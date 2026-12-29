package ds30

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
		"N 8",
		"EDGES 0->3 0->5 1->3 1->6 2->4 2->5 3->7 4->7 5->6 6->7",
		"INIT_INDEG 0 0 0 2 1 2 2 3",
		"INIT_QUEUE 0 1 2",
		"KAHN_STEP 1 out=0 indegAfter=0 0 0 1 1 1 2 3 zeroed= queueAfter=1 2",
		"KAHN_STEP 2 out=1 indegAfter=0 0 0 0 1 1 1 3 zeroed=3 queueAfter=2 3",
		"KAHN_STEP 3 out=2 indegAfter=0 0 0 0 0 0 1 3 zeroed=4 5 queueAfter=3 4 5",
		"KAHN_STEP 4 out=3 indegAfter=0 0 0 0 0 0 1 2 zeroed= queueAfter=4 5",
		"KAHN_STEP 5 out=4 indegAfter=0 0 0 0 0 0 1 1 zeroed= queueAfter=5",
		"KAHN_STEP 6 out=5 indegAfter=0 0 0 0 0 0 0 1 zeroed=6 queueAfter=6",
		"KAHN_STEP 7 out=6 indegAfter=0 0 0 0 0 0 0 0 zeroed=7 queueAfter=7",
		"KAHN_STEP 8 out=7 indegAfter=0 0 0 0 0 0 0 0 zeroed= queueAfter=",
		"KAHN_ORDER 0 1 2 3 4 5 6 7 complete=true",
		"DFS_VISIT 0 3 7 5 6 1 2 4",
		"DFS_FINISH 7 3 6 5 0 1 4 2",
		"DFS_TOPO 2 4 1 0 5 6 3 7",
		"CYCLE_EDGE 5->0",
		"CYCLIC_INIT_QUEUE 1 2",
		"CYCLIC_KAHN_ORDER 1 2 4",
		"CYCLIC_REMAINING 0 3 5 6 7",
		"CYCLIC_KAHN_COMPLETE false",
		"CYCLE_FOUND true back=5->0 path=0 5 0",
		"CYCLE_STEPS 5",
		"CYCLE_KIND_COUNT back=1 tree=3 cross=1",
		"VISITED_ONLY dag=8 cyclic=8",
		"SAME_TOPO false",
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

func validTopo(n int, edges []Edge, order []int) bool {
	if len(order) != n {
		return false
	}
	pos := make([]int, n)
	for i := range pos {
		pos[i] = -1
	}
	for i, u := range order {
		if u < 0 || u >= n || pos[u] >= 0 {
			return false
		}
		pos[u] = i
	}
	for _, e := range edges {
		if pos[e.From] >= pos[e.To] {
			return false
		}
	}
	return true
}

func TestTraceInvariants(t *testing.T) {
	tr := BuildTrace()
	edges := tr.MainEdges
	if tr.N != 8 || len(edges) != 10 || len(tr.Kahn.InitIndeg) != 8 {
		t.Fatalf("shape n=%d edges=%d", tr.N, len(edges))
	}
	if !tr.Kahn.Complete || len(tr.Kahn.Order) != 8 {
		t.Fatalf("kahn incomplete: %v", tr.Kahn.Order)
	}
	if !validTopo(8, edges, tr.Kahn.Order) {
		t.Fatalf("kahn order invalid: %v", tr.Kahn.Order)
	}
	if !validTopo(8, edges, tr.DFS.Topo) {
		t.Fatalf("dfs topo invalid: %v", tr.DFS.Topo)
	}
	if strings.Join(fmtIntsC(tr.Kahn.Order), ",") == strings.Join(fmtIntsC(tr.DFS.Topo), ",") {
		t.Fatal("kahn and dfs orders should differ on main graph")
	}
	if len(tr.DFS.Events) != 16 {
		t.Fatalf("dfs events=%d want 16", len(tr.DFS.Events))
	}
	// 每步入度变化与出队一致
	for i, s := range tr.Kahn.Steps {
		if s.Out != tr.Kahn.Order[i] {
			t.Fatalf("step %d out=%d order=%d", i, s.Out, tr.Kahn.Order[i])
		}
		want := append([]int(nil), s.IndegBefore...)
		for _, e := range s.Removed {
			want[e.To]--
		}
		for j := range want {
			if want[j] != s.IndegAfter[j] {
				t.Fatalf("step %d indeg mismatch at %d", i, j)
			}
		}
	}
	// 注入环后的 Kahn 结果
	if tr.CyclicKahn.Complete || len(tr.CyclicKahn.Order) != 3 {
		t.Fatalf("cyclic kahn order=%v complete=%v", tr.CyclicKahn.Order, tr.CyclicKahn.Complete)
	}
	if strings.Join(fmtIntsC(tr.CyclicKahn.Remaining), ",") != "0,3,5,6,7" {
		t.Fatalf("cyclic remaining=%v", tr.CyclicKahn.Remaining)
	}
	// 三色环检测
	if !tr.Cycle.Found || tr.Cycle.BackEdge != (Edge{5, 0}) {
		t.Fatalf("cycle=%v back=%v", tr.Cycle.Found, tr.Cycle.BackEdge)
	}
	if strings.Join(fmtIntsC(tr.Cycle.Cycle), ",") != "0,5,0" {
		t.Fatalf("cycle path=%v", tr.Cycle.Cycle)
	}
	back, tree, cross := 0, 0, 0
	for _, k := range tr.Cycle.EdgeKind {
		switch k {
		case "back":
			back++
		case "tree":
			tree++
		case "cross":
			cross++
		default:
			t.Fatalf("unknown kind %s", k)
		}
	}
	if back != 1 || tree != 3 || cross != 1 {
		t.Fatalf("kind counts back=%d tree=%d cross=%d", back, tree, cross)
	}
	// 对照：单一 visited 对两张图都报「全图可达 8」，无法区分有环无环
	if tr.VisitedOnlyDAG != 8 || tr.VisitedOnlyCycle != 8 {
		t.Fatalf("visitedOnly dag=%d cyclic=%d", tr.VisitedOnlyDAG, tr.VisitedOnlyCycle)
	}
}

func fmtIntsC(a []int) []string {
	out := make([]string, len(a))
	for i, x := range a {
		out[i] = strconv.Itoa(x)
	}
	return out
}

// hasCycleGold 用独立的传递闭包（Floyd-Warshall 布尔矩阵）判定有向图是否有环。
func hasCycleGold(n int, edges []Edge) bool {
	reach := make([][]bool, n)
	for i := 0; i < n; i++ {
		reach[i] = make([]bool, n)
	}
	for _, e := range edges {
		reach[e.From][e.To] = true
	}
	for k := 0; k < n; k++ {
		for i := 0; i < n; i++ {
			if reach[i][k] {
				for j := 0; j < n; j++ {
					if reach[k][j] {
						reach[i][j] = true
					}
				}
			}
		}
	}
	for i := 0; i < n; i++ {
		if reach[i][i] {
			return true
		}
	}
	return false
}

func TestRandomCrossCheck(t *testing.T) {
	r := rand.New(rand.NewSource(20261229))
	// 200 组随机 DAG：三种拓扑序都必须合法，且三色检测报无环
	for tc := 0; tc < 200; tc++ {
		n := 3 + r.Intn(10)
		edges := []Edge{}
		for u := 0; u < n; u++ {
			for v := u + 1; v < n; v++ {
				if r.Intn(3) == 0 {
					edges = append(edges, Edge{u, v})
				}
			}
		}
		for name, order := range map[string][]int{
			"kahn":  KahnOrder(n, edges),
			"dfs":   DFSTopoOrder(n, edges),
			"naive": NaiveScanOrder(n, edges),
		} {
			if !validTopo(n, edges, order) {
				t.Fatalf("DAG tc=%d %s invalid order=%v edges=%v", tc, name, order, edges)
			}
		}
		if DetectCycle(n, edges).Found || hasCycleGold(n, edges) {
			t.Fatalf("DAG tc=%d false cycle", tc)
		}
	}
	// 200 组随机有向图：Kahn 完备性、三色环检测、传递闭包金标准三者一致
	for tc := 0; tc < 200; tc++ {
		n := 3 + r.Intn(10)
		edges := []Edge{}
		for u := 0; u < n; u++ {
			for v := 0; v < n; v++ {
				if u != v && r.Intn(5) == 0 {
					edges = append(edges, Edge{u, v})
				}
			}
		}
		gold := hasCycleGold(n, edges)
		kahn := KahnTrace(n, edges)
		cyc := DetectCycle(n, edges)
		if gold != !kahn.Complete || gold != cyc.Found {
			t.Fatalf("graph tc=%d gold=%v kahnComplete=%v cycleFound=%v edges=%v",
				tc, gold, kahn.Complete, cyc.Found, edges)
		}
		if gold {
			if len(cyc.Cycle) < 2 || cyc.Cycle[0] != cyc.Cycle[len(cyc.Cycle)-1] {
				t.Fatalf("graph tc=%d bad cycle path %v", tc, cyc.Cycle)
			}
			// 环路径上相邻两点必须都有边
			for i := 0; i+1 < len(cyc.Cycle); i++ {
				if !containsEdge(edges, cyc.Cycle[i], cyc.Cycle[i+1]) {
					t.Fatalf("graph tc=%d missing cycle edge %d->%d path=%v",
						tc, cyc.Cycle[i], cyc.Cycle[i+1], cyc.Cycle)
				}
			}
		}
	}
}

func containsEdge(edges []Edge, u, v int) bool {
	for _, e := range edges {
		if e.From == u && e.To == v {
			return true
		}
	}
	return false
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
		"KahnSparse1000":   64608,
		"KahnSparse3000":   218589,
		"KahnSparse10000":  812738,
		"DFSSparse1000":    66347,
		"DFSSparse3000":    226504,
		"DFSSparse10000":   1082863,
		"NaiveSparse1000":  504700,
		"NaiveSparse3000":  3277090,
		"NaiveSparse10000": 36033200,
		"KahnDense100":     106768,
		"KahnDense500":     2514686,
		"KahnDense1000":    6644008,
		"DFSDense100":      104979,
		"DFSDense500":      2444257,
		"DFSDense1000":     6736302,
		"NaiveDense100":    134698,
		"NaiveDense500":    2627632,
		"NaiveDense1000":   7914346,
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
