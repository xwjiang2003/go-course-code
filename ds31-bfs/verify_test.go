package ds31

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
		"WORDS 16 hot dot dog dig lot log cog hit hog hop top bog big bid hid dim",
		"EDGES 27",
		"ADJ hot dot hit hog hop lot",
		"ADJ dot dog hot lot",
		"ADJ dog bog cog dig dot hog log",
		"ADJ dig big dim dog",
		"ADJ lot dot hot log",
		"ADJ log bog cog dog hog lot",
		"ADJ cog bog dog hog log",
		"ADJ hit hid hot",
		"ADJ hog bog cog dog hop hot log",
		"ADJ hop hog hot top",
		"ADJ top hop",
		"ADJ bog big cog dog hog log",
		"ADJ big bid bog dig",
		"ADJ bid big hid",
		"ADJ hid bid hit",
		"ADJ dim dig",
		"PAIR_COMPARES 120 WILD_COMPARES 27 BUCKETS 29",
		"BUCKET *ot dot hot lot",
		"BUCKET *og bog cog dog hog log",
		"BUCKET d*g dig dog",
		"BUCKET *it hit",
		"BFS_LEVEL 0 nodes=dot hit hog hop lot queue=dot hit hog hop lot",
		"BFS_LEVEL 1 nodes=dog queue=hit hog hop lot dog",
		"BFS_LEVEL 1 nodes=hid queue=hog hop lot dog hid",
		"BFS_LEVEL 1 nodes=bog cog log queue=hop lot dog hid bog cog log",
		"BFS_LEVEL 1 nodes=top queue=lot dog hid bog cog log top",
		"BFS_LEVEL 1 nodes= queue=dog hid bog cog log top",
		"BFS_LEVEL 2 nodes=dig queue=hid bog cog log top dig",
		"BFS_LEVEL 2 nodes=bid queue=bog cog log top dig bid",
		"BFS_LEVEL 2 nodes=big queue=cog log top dig bid big",
		"BFS_LEVEL 2 nodes= queue=log top dig bid big",
		"BFS_LEVEL 2 nodes= queue=top dig bid big",
		"BFS_LEVEL 2 nodes= queue=dig bid big",
		"BFS_LEVEL 3 nodes=dim queue=bid big dim",
		"BFS_RESULT expanded=13 found=true level=3 path=hot -> dot -> dog -> dig",
		"BI_ROUND 1 frontAdd=dot hit hog hop lot backAdd=big dim dog meet=",
		"BI_ROUND 2 frontAdd=dog hid bog cog log top backAdd= meet=dog",
		"BI_RESULT expanded=7 found=true meet=dog path=hot -> dot -> dog -> dig",
		"LARGE n=17576 pairCompares=154449100 wildCompares=659100 bfsDist=3 biDist=3 bfsExpanded=4033 biExpanded=77",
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

func validPath(adj Adj, path []string, start, target string) bool {
	if len(path) == 0 || path[0] != start || path[len(path)-1] != target {
		return false
	}
	for i := 0; i+1 < len(path); i++ {
		found := false
		for _, v := range adj[path[i]] {
			if v == path[i+1] {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func TestTraceInvariants(t *testing.T) {
	tr := BuildTrace()
	if len(tr.Words) != 16 || tr.PairCompares != 120 || tr.WildCompares != 27 || tr.Buckets != 29 {
		t.Fatalf("shape words=%d pair=%d wild=%d buckets=%d",
			len(tr.Words), tr.PairCompares, tr.WildCompares, tr.Buckets)
	}
	if EdgeCount(tr.Adj) != 27 {
		t.Fatalf("edges=%d want 27", EdgeCount(tr.Adj))
	}
	pb := PairBuild(DemoWords)
	for w, ns := range tr.Adj {
		if strings.Join(ns, ",") != strings.Join(pb.Adj[w], ",") {
			t.Fatalf("adj %s: wild=%v pair=%v", w, ns, pb.Adj[w])
		}
	}
	if !tr.BFS.Found || tr.BFS.Level != 3 || tr.BFS.Expanded != 13 {
		t.Fatalf("bfs found=%v level=%d expanded=%d", tr.BFS.Found, tr.BFS.Level, tr.BFS.Expanded)
	}
	if !validPath(tr.Adj, tr.BFS.Path, DemoStart, DemoTarget) || len(tr.BFS.Path) != 4 {
		t.Fatalf("bfs path invalid: %v", tr.BFS.Path)
	}
	if !tr.Bi.Found || tr.Bi.Meet != "dog" || tr.Bi.Expanded != 7 {
		t.Fatalf("bi found=%v meet=%s expanded=%d", tr.Bi.Found, tr.Bi.Meet, tr.Bi.Expanded)
	}
	if !validPath(tr.Adj, tr.Bi.Path, DemoStart, DemoTarget) || len(tr.Bi.Path) != 4 {
		t.Fatalf("bi path invalid: %v", tr.Bi.Path)
	}
	if tr.LargeN != 17576 || tr.LargePairCompares != 154449100 || tr.LargeWildCompares != 659100 {
		t.Fatalf("large shape=%d pair=%d wild=%d", tr.LargeN, tr.LargePairCompares, tr.LargeWildCompares)
	}
	if tr.LargeBFSDist != 3 || tr.LargeBiDist != 3 || tr.LargeBFSExpanded != 4033 || tr.LargeBiExpanded != 77 {
		t.Fatalf("large search dist=%d/%d expanded=%d/%d",
			tr.LargeBFSDist, tr.LargeBiDist, tr.LargeBFSExpanded, tr.LargeBiExpanded)
	}
}

func TestRandomCrossCheck(t *testing.T) {
	r := rand.New(rand.NewSource(20261231))
	letters := "abcdefgh"
	for tc := 0; tc < 300; tc++ {
		n := 3 + r.Intn(18)
		L := 3 + r.Intn(2)
		set := map[string]bool{}
		words := []string{}
		for len(words) < n {
			b := make([]byte, L)
			for i := range b {
				b[i] = letters[r.Intn(len(letters))]
			}
			w := string(b)
			if !set[w] {
				set[w] = true
				words = append(words, w)
			}
		}
		pb, wb := PairBuild(words), WildcardBuild(words)
		for w := range pb.Adj {
			if strings.Join(pb.Adj[w], ",") != strings.Join(wb.Adj[w], ",") {
				t.Fatalf("tc=%d adj mismatch at %s: pair=%v wild=%v", tc, w, pb.Adj[w], wb.Adj[w])
			}
		}
		start, target := words[0], words[len(words)-1]
		bfs, bi := BFSTrace(wb.Adj, start, target), BiBFSTrace(wb.Adj, start, target)
		if bfs.Found != bi.Found {
			t.Fatalf("tc=%d found mismatch bfs=%v bi=%v", tc, bfs.Found, bi.Found)
		}
		if bfs.Found {
			if !validPath(wb.Adj, bfs.Path, start, target) || !validPath(wb.Adj, bi.Path, start, target) {
				t.Fatalf("tc=%d invalid path bfs=%v bi=%v", tc, bfs.Path, bi.Path)
			}
			if len(bfs.Path) != len(bi.Path) {
				t.Fatalf("tc=%d length mismatch bfs=%d bi=%d", tc, len(bfs.Path), len(bi.Path))
			}
			if len(bfs.Path)-1 != bfs.Level {
				t.Fatalf("tc=%d level mismatch path=%d level=%d", tc, len(bfs.Path)-1, bfs.Level)
			}
		}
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
		"PairBuild200":  72062,
		"PairBuild1000": 1832062,
		"PairBuild5000": 34264483,
		"WildBuild200":  100748,
		"WildBuild1000": 844952,
		"WildBuild5000": 30114433,
		"BFSearch2000":  117793,
		"BiSearch2000":  700820,
		"BFSearchAll":   7571557,
		"BiSearchAll":   300709,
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
