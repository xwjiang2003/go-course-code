package ds26

import (
	"errors"
	"fmt"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// 逐位断言 probe_raw.txt 与讲稿口径
func TestProbeFacts(t *testing.T) {
	raw, err := os.ReadFile("probe_raw.txt")
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	want := []string{
		"DEMO=[7 2 9 4 1 8 3 6] K=3 MAXVAL=10 TOPK=[9 8 7] KTH=7",
		"INSERT rounds=7 cmp=",
		"HEAP cmp=",
		"SELECT rounds=",
		"COUNT buckets=11 steps=8",
		"TS=[3 8 11 5 6 13] target=24 pair=(2,5) naive_cmp=12 map_lookups=6 trace_steps=6",
		"M=1000 ok=true M=100000000 err=counting range too wide alloc_int64_bytes=800000008",
	}
	for _, w := range want {
		if !strings.Contains(s, w) {
			t.Errorf("probe_raw missing %q", w)
		}
	}
}

// probe 数字与代码真实一致
func TestProbeNumbers(t *testing.T) {
	demo := []int{7, 2, 9, 4, 1, 8, 3, 6}
	_, ins, insCmp := InsertionSortTrace(demo)
	if len(ins) != 7 || insCmp != 20 {
		t.Errorf("insertion trace=%d cmp=%d, want 7/20", len(ins), insCmp)
	}
	_, hs, hCmp, hSw := HeapTopKTrace(demo, 3)
	if len(hs) != 8 || hCmp != 5 || hSw != 2 {
		t.Errorf("heap trace=%d cmp=%d replace=%d, want 8/5/2", len(hs), hCmp, hSw)
	}
	kth, sel := QuickSelectTrace(demo, 3)
	if kth != 7 || len(sel) != 4 || sel[0].Pivot != 4 {
		t.Errorf("select kth=%d rounds=%d pivot=%d", kth, len(sel), sel[0].Pivot)
	}
	_, cs := CountTopKTrace(demo, 3, 10)
	if len(cs) != 8 {
		t.Errorf("count steps=%d", len(cs))
	}
	_, _, naiveCmp := TwoSumNaive([]int{3, 8, 11, 5, 6, 13}, 24)
	_, _, lookups := TwoSumMap([]int{3, 8, 11, 5, 6, 13}, 24)
	if naiveCmp != 12 || lookups != 6 {
		t.Errorf("twosum cmp=%d lookups=%d", naiveCmp, lookups)
	}
	_, err := CountTopK(demo, 3, 100000000)
	if !errors.Is(err, ErrValueRangeTooWide) {
		t.Errorf("wide range err=%v", err)
	}
}

// 1000 组随机暴力对照：四种 Top-K、第 K 大、Two-Sum 两写法
func TestRandomBruteForce(t *testing.T) {
	rng := rand.New(rand.NewSource(20261225))
	for round := 0; round < 1000; round++ {
		n := 1 + rng.Intn(24)
		maxVal := 1 + rng.Intn(40)
		a := make([]int, n)
		for i := range a {
			a[i] = rng.Intn(maxVal)
		}
		k := 1 + rng.Intn(n)
		b := slices.Clone(a)
		slices.Sort(b)
		want := make([]int, k)
		for i := 0; i < k; i++ {
			want[i] = b[n-1-i]
		}
		for name, got := range map[string][]int{
			"Sort":  SortTopK(a, k),
			"Heap":  HeapTopK(a, k),
			"Quick": QuickSelectTopK(a, k),
			"Count": func() []int { o, _ := CountTopK(a, k, maxVal-1); return o }(),
		} {
			if !slices.Equal(got, want) {
				t.Fatalf("round %d %s: got %v want %v (a=%v k=%d)", round, name, got, want, a, k)
			}
		}
		kth, ok := KthLargest(a, k)
		if !ok || kth != want[k-1] {
			t.Fatalf("round %d KthLargest got %d want %d", round, kth, want[k-1])
		}
		kt, _ := QuickSelectTrace(a, k)
		if kt != want[k-1] {
			t.Fatalf("round %d QuickSelectTrace got %d want %d", round, kt, want[k-1])
		}
		// Two-Sum：数组至少两个元素时挑一对保证有解
		if len(a) >= 2 {
			ts := slices.Clone(a)
			ti, tj := rng.Intn(len(ts)), rng.Intn(len(ts))
			for ti == tj {
				tj = rng.Intn(len(ts))
			}
			target := ts[ti] + ts[tj]
			i1, j1, _ := TwoSumNaive(ts, target)
			i2, j2, _ := TwoSumMap(ts, target)
			hit := func(i, j int) bool {
				return i >= 0 && j >= 0 && i < len(ts) && j < len(ts) && i != j && ts[i]+ts[j] == target
			}
			if !hit(i1, j1) || !hit(i2, j2) {
				t.Fatalf("round %d TwoSum bad pair (%d,%d) (%d,%d) target=%d a=%v", round, i1, j1, i2, j2, target, ts)
			}
		}
	}
}

func medianOf(vals []float64) float64 {
	slices.Sort(vals)
	m := len(vals) / 2
	if len(vals)%2 == 1 {
		return vals[m]
	}
	return (vals[m-1] + vals[m]) / 2
}

func TestBenchMedians(t *testing.T) {
	b, err := os.ReadFile("bench_raw.txt")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][]float64{}
	for _, ln := range strings.Split(string(b), "\n") {
		m := strings.Fields(ln)
		if len(m) < 6 || !strings.HasPrefix(m[0], "Benchmark") {
			continue
		}
		ns, err := strconv.ParseFloat(m[2], 64)
		if err != nil {
			continue
		}
		name := strings.TrimPrefix(m[0], "Benchmark")
		if idx := strings.LastIndex(name, "-"); idx > 0 {
			name = name[:idx]
		}
		got[name] = append(got[name], ns)
	}
	for k, v := range got {
		if len(v) != 5 {
			t.Errorf("%s has %d samples, want 5", k, len(v))
		}
	}
	// 讲稿引用的关键中位数（1% 容差），随本轮 bench_raw.txt 校准
	check := map[string]float64{
		"TopK/Sort/n1000000_M1000":       91281000,
		"TopK/Heap/n1000000_M1000":       1088446,
		"TopK/Count/n1000000_M1000":      1170800,
		"TopK/Quick/n1000000_M1000":      9161738,
		"TopK/Sort/n1000000_M100000000":  185438300,
		"TopK/Heap/n1000000_M100000000":  1142576,
		"TopK/Quick/n1000000_M100000000": 18075183,
		"TopK/Count/n1000000_M100000000": 4,
		"TopK/Count/n100000_M1000":       107263,
		"TopK/Heap/n100000_M1000":        116793,
		"TwoSum/Naive/n1000":             322496,
		"TwoSum/Map/n1000":               35061,
		"TwoSum/Naive/n10000":            17228485,
		"TwoSum/Map/n10000":              227035,
		"TwoSum/Naive/n100000":           86969500,
		"TwoSum/Map/n100000":             2432963,
	}
	for k, want := range check {
		v, ok := got[k]
		if !ok {
			t.Errorf("missing bench %s", k)
			continue
		}
		med := medianOf(v)
		tol := max(1.0, want*0.01)
		if med < want-tol || med > want+tol {
			t.Errorf("%s median=%.0f want %.0f", k, med, want)
		}
	}
	fmt.Println("BENCH sample count check OK:", len(got), "cases")
}
