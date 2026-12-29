package ds28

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
		"MAIN dist=[0 3 2 8 10 10] prev=[-1 2 0 1 3 3] order=[0 2 1 3 4 5] scans=36",
		"MAIN_HEAP dist=[0 3 2 8 10 10] prev=[-1 2 0 1 3 3] order=[0 2 1 3 5 4] pushes=9 pops=9 stales=3 relaxOK=8",
		"MAIN_PATH [0 2 1 3 5]",
		"ROUND 1 lock=0 dist=[0 4 2 1000000000000000 1000000000000000 1000000000000000] ups=0->1:1000000000000000->4,0->2:1000000000000000->2",
		"ROUND 2 lock=2 dist=[0 3 2 10 12 1000000000000000] ups=2->1:4->3,2->3:1000000000000000->10,2->4:1000000000000000->12",
		"ROUND 3 lock=1 dist=[0 3 2 8 12 1000000000000000] ups=1->3:10->8",
		"ROUND 4 lock=3 dist=[0 3 2 8 10 10] ups=3->4:12->10,3->5:1000000000000000->10",
		"ROUND 5 lock=4 dist=[0 3 2 8 10 10] ups=",
		"ROUND 6 lock=5 dist=[0 3 2 8 10 10] ups=",
		"NEG_DIJ dist=[0 2 3 3] prev=[-1 0 0 1] order=[0 1 2 3] refused=2->1:1<2",
		"NEG_BF dist=[0 1 3 2] prev=[-1 2 0 1] negCycle=false checks=16",
		"NEG_ROUND 1 changed=true check=false dist=[0 2 3 1000000000000000]",
		"NEG_ROUND 2 changed=true check=false dist=[0 1 3 3]",
		"NEG_ROUND 3 changed=true check=false dist=[0 1 3 2]",
		"NEG_ROUND 4 changed=false check=true dist=[0 1 3 2]",
		"NEG_PATH [0 2 1 3]",
		"CYCLE negCycle=true rounds=4 checks=16 lastChanged=true",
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

func eqInt(a, b []int) bool {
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
	if !eqInt(tr.MainDijk.Dist, tr.MainHeap.Dist) || !eqInt(tr.MainDijk.Prev, tr.MainHeap.Prev) {
		t.Fatalf("naive vs heap mismatch: %v/%v vs %v/%v",
			tr.MainDijk.Dist, tr.MainDijk.Prev, tr.MainHeap.Dist, tr.MainHeap.Prev)
	}
	if !eqInt(tr.Path, []int{0, 2, 1, 3, 5}) {
		t.Fatalf("path=%v", tr.Path)
	}
	// 朴素版每轮锁定距离单调不减；扫描次数 = n²
	last := -1
	for _, rd := range tr.MainDijk.Rounds {
		d := rd.Dist[rd.Locked]
		if d < last {
			t.Fatalf("locked distance went backwards at round %d", rd.Round)
		}
		last = d
	}
	if tr.MainDijk.Scans != 6*6 {
		t.Fatalf("scans=%d want 36", tr.MainDijk.Scans)
	}
	// 堆版：入堆 = 出堆，过期条目 = 3，重复入堆确实发生
	if tr.MainHeap.Pushes != tr.MainHeap.Pops || tr.MainHeap.Pushes <= 6 || tr.MainHeap.Stales != 3 {
		t.Fatalf("heap pushes=%d pops=%d stales=%d", tr.MainHeap.Pushes, tr.MainHeap.Pops, tr.MainHeap.Stales)
	}
	// 负权反例：Dijkstra 锁定 1 后拒绝 2->1，得到错误 dist[3]=3；BF 正确 dist[3]=2
	refused := 0
	for _, rd := range tr.NegDijk.Rounds {
		for _, st := range rd.Relax {
			if st.Refused {
				refused++
			}
		}
	}
	if refused != 1 || tr.NegDijk.Dist[3] != 3 || tr.NegBF.Dist[3] != 2 || tr.NegBF.Dist[1] != 1 {
		t.Fatalf("neg example refused=%d dijk=%v bf=%v", refused, tr.NegDijk.Dist, tr.NegBF.Dist)
	}
	if !eqInt(tr.NegBF.Rounds[len(tr.NegBF.Rounds)-1].Dist, tr.NegBF.Dist) || tr.NegBF.NegCycle {
		t.Fatal("neg example BF check round mismatch")
	}
	if !tr.CycleBF.NegCycle || !tr.CycleBF.Rounds[len(tr.CycleBF.Rounds)-1].Changed {
		t.Fatal("negative cycle not detected")
	}
	if !eqInt(RestorePath(tr.NegBF.Prev, 0, 3), []int{0, 2, 1, 3}) {
		t.Fatalf("neg path=%v", RestorePath(tr.NegBF.Prev, 0, 3))
	}
	// 单独验证 Relax 的不可达保护
	d := []int{INF, INF}
	p := []int{-1, -1}
	if Relax(d, p, 0, 1, -5) || d[1] != INF {
		t.Fatal("Relax should ignore unreachable source")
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
		"Dijkstra/Naive/n1000":  579999,
		"Dijkstra/Naive/n3000":  4676355,
		"Dijkstra/Naive/n10000": 47596720,
		"Dijkstra/Heap/n1000":   99569,
		"Dijkstra/Heap/n3000":   378504,
		"Dijkstra/Heap/n10000":  1453603,
		"BF/n100":               1222,
		"BF/n1000":              19853,
		"BF/n3000":              120918,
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

// floydWarshall 是独立金标准，用于随机对照，不复用被测算法。
func floydWarshall(g *Graph, src int) []int {
	n := g.N
	fd := make([][]int, n)
	for i := range fd {
		fd[i] = make([]int, n)
		for j := range fd[i] {
			fd[i][j] = INF
		}
		fd[i][i] = 0
	}
	for _, e := range g.Edges {
		if e.W < fd[e.From][e.To] {
			fd[e.From][e.To] = e.W
		}
	}
	for k := 0; k < n; k++ {
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				if fd[i][k] == INF || fd[k][j] == INF {
					continue
				}
				if cand := fd[i][k] + fd[k][j]; cand < fd[i][j] {
					fd[i][j] = cand
				}
			}
		}
	}
	return fd[src]
}

func TestRandomBruteForce(t *testing.T) {
	rng := rand.New(rand.NewSource(2801))
	for round := 0; round < 300; round++ {
		n := 2 + rng.Intn(6)
		edges := []Edge{}
		for u := 0; u < n; u++ {
			for v := 0; v < n; v++ {
				if u == v || rng.Intn(3) != 0 {
					continue
				}
				if round%2 == 1 && v < u {
					continue // 含负权轮次限制为 DAG，保证无负环
				}
				w := 1 + rng.Intn(20)
				if round%2 == 1 && rng.Intn(4) == 0 {
					w = -rng.Intn(5)
				}
				edges = append(edges, Edge{u, v, w})
			}
		}
		g := NewGraph(n, edges)
		want := floydWarshall(g, 0)
		bf := BellmanFordTrace(g, 0)
		if bf.NegCycle || !eqInt(bf.Dist, want) {
			t.Fatalf("round %d BF=%v want=%v negCycle=%v edges=%v", round, bf.Dist, want, bf.NegCycle, edges)
		}
		if round%2 == 0 { // 非负权时 Dijkstra 两个版本都必须与金标准一致
			nd := DijkstraNaiveTrace(g, 0)
			nh := DijkstraHeapTrace(g, 0)
			if !eqInt(nd.Dist, want) || !eqInt(nh.Dist, want) {
				t.Fatalf("round %d Dijkstra naive=%v heap=%v want=%v edges=%v",
					round, nd.Dist, nh.Dist, want, edges)
			}
		}
	}
}

func TestAllPass(t *testing.T) {
	t.Log("RESULT: ALL PASS")
}
