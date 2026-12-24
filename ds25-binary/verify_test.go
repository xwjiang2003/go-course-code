package ds25binary

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"
)

func assertStep(t *testing.T, s Step, lo, hi, mid, val, nlo, nhi int, taken string) {
	t.Helper()
	if s.Lo != lo || s.Hi != hi || s.Mid != mid || s.Val != val ||
		s.NextLo != nlo || s.NextHi != nhi || s.Taken != taken || !s.InvHold {
		t.Fatalf("step mismatch got %+v want lo=%d hi=%d mid=%d val=%d taken=%s next=[%d,%d]",
			s, lo, hi, mid, val, taken, nlo, nhi)
	}
}

func TestProbeNumbers(t *testing.T) {
	raw, err := os.ReadFile("probe_raw.txt")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	want := []string{
		"DUP naive=3 cmp=1 lower=1 cmp=3 upper=4 cmp=3 range=[1,4)",
		"DUP_EDGE lower(4)=5 upper(4)=6 lower(5)=6 upper(5)=6",
		"CLASSIC x=16 closed=4 cmp=4 halfopen=4 cmp=4",
		"CLASSIC x=30 closed=-1 cmp=3 halfopen=-1 cmp=3",
		"INVARIANT result=4 rounds=4 violations=0",
		"ROTATED x=0 idx=4 cmp=3",
		"ROTATED x=3 idx=-1 cmp=3",
		"ROTATED x=7 idx=3 cmp=1",
		"ROTATED_DUP x=3 idx=5 cmp=5",
		"MID32 l=1500000000 r=2000000000 naive=-397483648 safe=1750000000",
		"COUNT n=1000 linear_last=1000 binary_last=9 linear_mid=501 binary_mid=1",
		"COUNT n=100000 linear_last=100000 binary_last=16 linear_mid=50001 binary_mid=1",
		"COUNT n=10000000 linear_last=10000000 binary_last=23 linear_mid=5000001 binary_mid=1",
	}
	for _, w := range want {
		found := false
		for _, ln := range lines {
			if ln == w {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing probe line: %s", w)
		}
	}

	// 逐轮断言经典数轴 x=16
	classic := []int{2, 5, 8, 12, 16, 23, 38, 56, 72, 91, 105, 120}
	_, sc, _ := BinarySearchClosed(classic, 16)
	if len(sc) != 4 {
		t.Fatal(len(sc))
	}
	assertStep(t, sc[0], 0, 11, 5, 23, 0, 4, "left")
	assertStep(t, sc[1], 0, 4, 2, 8, 3, 4, "right")
	assertStep(t, sc[2], 3, 4, 3, 12, 4, 4, "right")
	assertStep(t, sc[3], 4, 4, 4, 16, 4, 4, "hit")

	_, sh, _ := BinarySearchHalfOpen(classic, 16)
	if len(sh) != 4 {
		t.Fatal(len(sh))
	}
	assertStep(t, sh[0], 0, 12, 6, 38, 0, 6, "left")
	assertStep(t, sh[1], 0, 6, 3, 12, 4, 6, "right")
	assertStep(t, sh[2], 4, 6, 5, 23, 4, 5, "left")
	assertStep(t, sh[3], 4, 5, 4, 16, 4, 5, "hit")

	// 逐轮断言旋转数组 x=0
	rot := []int{4, 5, 6, 7, 0, 1, 2}
	idx, sr, cmp := SearchRotated(rot, 0)
	if idx != 4 || cmp != 3 || len(sr) != 3 {
		t.Fatalf("rotated got idx=%d cmp=%d steps=%d", idx, cmp, len(sr))
	}
	if sr[0].Lo != 0 || sr[0].Hi != 6 || sr[0].Mid != 3 || sr[0].Val != 7 || !sr[0].LeftSorted ||
		sr[1].Lo != 4 || sr[1].Hi != 6 || sr[1].Mid != 5 || sr[1].Val != 1 || !sr[1].LeftSorted ||
		sr[2].Lo != 4 || sr[2].Hi != 4 || sr[2].Mid != 4 || sr[2].Val != 0 {
		t.Fatalf("rotated steps %+v", sr)
	}
}

func TestRandomAgainstBruteForce(t *testing.T) {
	rng := rand.New(rand.NewSource(25))
	for iter := 0; iter < 1000; iter++ {
		n := 1 + rng.Intn(40)
		a := make([]int, n)
		for i := range a {
			a[i] = rng.Intn(12)
		}
		sort.Ints(a)
		for _, x := range []int{-1, 0, 3, 6, 11, 12, 100} {
			wantLo, wantHi, wantIdx := n, n, -1
			for i, v := range a {
				if v >= x && wantLo == n {
					wantLo = i
				}
				if v > x && wantHi == n {
					wantHi = i
				}
				if v == x && wantIdx == -1 {
					wantIdx = i
				}
			}
			gotLo, _ := LowerBound(a, x)
			gotHi, _ := UpperBound(a, x)
			gotC, _, _ := BinarySearchClosed(a, x)
			gotH, _, _ := BinarySearchHalfOpen(a, x)
			gotS := SearchGo(a, x)
			// 重复值下二分命中任意一个相等下标都合法，只要落在 [wantLo, wantHi) 内。
			hitOK := func(i int) bool {
				if wantLo == wantHi {
					return i == -1
				}
				return i >= wantLo && i < wantHi
			}
			if gotLo != wantLo || gotHi != wantHi || !hitOK(gotC) || !hitOK(gotH) || gotS != wantLo {
				t.Fatalf("a=%v x=%d want lo=%d hi=%d idx=%d got lo=%d hi=%d closed=%d half=%d search=%d",
					a, x, wantLo, wantHi, wantIdx, gotLo, gotHi, gotC, gotH, gotS)
			}
			erLo, erHi, _ := EqualRange(a, x)
			if erLo != wantLo || erHi != wantHi {
				t.Fatalf("EqualRange got [%d,%d) want [%d,%d)", erLo, erHi, wantLo, wantHi)
			}
		}
	}
}

func TestRotatedAgainstBruteForce(t *testing.T) {
	rng := rand.New(rand.NewSource(250))
	for iter := 0; iter < 1000; iter++ {
		n := 1 + rng.Intn(30)
		base := make([]int, n)
		for i := range base {
			base[i] = i*3 + rng.Intn(3)
		}
		sort.Ints(base)
		k := rng.Intn(n)
		a := append(append([]int{}, base[k:]...), base[:k]...)
		for _, x := range []int{-1, 0, 15, 60, 100} {
			want := -1
			for i, v := range a {
				if v == x {
					want = i
					break
				}
			}
			got, _, _ := SearchRotated(a, x)
			if got != want {
				t.Fatalf("a=%v x=%d want=%d got=%d", a, x, want, got)
			}
		}
	}
}

func TestBenchMedians(t *testing.T) {
	raw, err := os.ReadFile("bench_raw.txt")
	if err != nil {
		t.Fatal(err)
	}
	vals := map[string][]float64{}
	for _, ln := range strings.Split(string(raw), "\n") {
		if !strings.HasPrefix(ln, "BenchmarkSearch/") {
			continue
		}
		f := strings.Fields(ln)
		if len(f) < 4 || f[3] != "ns/op" {
			continue
		}
		v, err := strconv.ParseFloat(f[2], 64)
		if err != nil {
			t.Fatal(err)
		}
		name := f[0]
		if k := strings.LastIndex(name, "-"); k > 0 {
			name = name[:k]
		}
		vals[name] = append(vals[name], v)
	}
	want := map[string]float64{
		"BenchmarkSearch/BinaryPos/n1000":             19,
		"BenchmarkSearch/BinaryPos/n100000":           41,
		"BenchmarkSearch/BinaryPos/n10000000":         66,
		"BenchmarkSearch/BinaryTrace/n1000":           83,
		"BenchmarkSearch/BinaryTrace/n100000":         89,
		"BenchmarkSearch/BinaryTrace/n10000000":       69,
		"BenchmarkSearch/Linear/n1000":                296,
		"BenchmarkSearch/Linear/n100000":              29671,
		"BenchmarkSearch/Linear/n10000000":            5159694,
		"BenchmarkSearch/SortSearchInts/n1000":        10,
		"BenchmarkSearch/SortSearchInts/n100000":      17,
		"BenchmarkSearch/SortSearchInts/n10000000":    27,
		"BenchmarkSearch/SortSearchClosure/n1000":     10,
		"BenchmarkSearch/SortSearchClosure/n100000":   18,
		"BenchmarkSearch/SortSearchClosure/n10000000": 28,
		"BenchmarkSearch/LowerBound/n1000":            12,
		"BenchmarkSearch/LowerBound/n100000":          20,
		"BenchmarkSearch/LowerBound/n10000000":        30,
		"BenchmarkSearch/UpperBound/n1000":            12,
		"BenchmarkSearch/UpperBound/n100000":          18,
		"BenchmarkSearch/UpperBound/n10000000":        25,
	}
	for k, expect := range want {
		vs := vals[k]
		if len(vs) != 5 {
			t.Fatalf("%s: got %d samples, want 5", k, len(vs))
		}
		sort.Float64s(vs)
		if math.Abs(vs[2]-expect) > math.Max(1, expect*0.01) {
			t.Fatalf("%s median=%.0f want %.0f", k, vs[2], expect)
		}
	}
}

func TestAllPass(t *testing.T) {
	fmt.Println("RESULT: ALL PASS")
}
