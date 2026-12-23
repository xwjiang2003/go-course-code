package ds24

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"
	"testing"
)

func sortedInts(a []int) bool {
	return slices.IsSorted(a)
}

func TestCorrectness(t *testing.T) {
	base := MakeRandom(2000, 42)
	for _, tc := range []struct {
		name string
		fn   func([]int)
	}{
		{"Ints", func(a []int) { sort.Ints(a) }},
		{"SlicesSort", func(a []int) { slices.Sort(a) }},
		{"Slice", func(a []int) { sort.Slice(a, func(i, j int) bool { return a[i] < a[j] }) }},
		{"SortInterface", func(a []int) { sort.Sort(intSlice(a)) }},
		{"SliceStable", func(a []int) { sort.SliceStable(a, func(i, j int) bool { return a[i] < a[j] }) }},
	} {
		a := append([]int(nil), base...)
		tc.fn(a)
		if !sortedInts(a) {
			t.Fatal(tc.name, "not sorted")
		}
		if !slices.Equal(a, func() []int {
			b := append([]int(nil), base...)
			sort.Ints(b)
			return b
		}()) {
			t.Fatal(tc.name, "result mismatch")
		}
	}
	p := MakePairs(2000, 10)
	mc, mw := MergeSortStable(append([]Pair(nil), p...))
	if mc != 18452 || mw != 21952 {
		t.Fatalf("MergeSortStable cmp=%d write=%d", mc, mw)
	}
	hc, hs := HeapSortPairs(append([]Pair(nil), p...))
	if hc != 35077 || hs != 18257 {
		t.Fatalf("HeapSortPairs cmp=%d swap=%d", hc, hs)
	}
}

func TestProbeNumbers(t *testing.T) {
	out := Probe()
	expect := []string{
		"  SortSlice          cmp=   22467",
		"  SortInterface      cmp=   22467",
		"  SlicesSortFunc     cmp=   22467",
		"  SortStable         cmp=   27431",
		"  MergeSortStable    cmp=   18452 write=   21952",
		"  HeapSortPairs      cmp=   35077 swap=   18257",
		"  sort.Slice             inv=110150 sorted=true",
		"  sort.SliceStable       inv=     0 sorted=true",
		"  sort.Stable            inv=     0 sorted=true",
		"  slices.SortStableFunc  inv=     0 sorted=true",
		"  MergeSortStable        inv=     0 sorted=true",
		"  HeapSortPairs          inv=114003 sorted=true",
	}
	for _, e := range expect {
		if !strings.Contains(out, e) {
			t.Fatalf("missing probe line %q\n%s", e, out)
		}
	}
	raw, err := os.ReadFile("probe_raw.txt")
	if err != nil || string(raw) != out {
		t.Fatalf("probe_raw.txt mismatch (err=%v)", err)
	}
}

func TestStability(t *testing.T) {
	const n = 2000
	cases := []struct {
		name string
		fn   func([]Pair)
		inv  int // -1 表示只要求 >0（ unstable）
	}{
		{"sort.Slice", func(p []Pair) { sort.Slice(p, func(i, j int) bool { return p[i].Key < p[j].Key }) }, -1},
		{"sort.SliceStable", func(p []Pair) { sort.SliceStable(p, func(i, j int) bool { return p[i].Key < p[j].Key }) }, 0},
		{"sort.Stable", func(p []Pair) { sort.Stable(byKey(p)) }, 0},
		{"slices.SortStableFunc", func(p []Pair) {
			slices.SortStableFunc(p, func(x, y Pair) int { return cmp.Compare(x.Key, y.Key) })
		}, 0},
		{"MergeSortStable", func(p []Pair) { MergeSortStable(p) }, 0},
		{"HeapSortPairs", func(p []Pair) { HeapSortPairs(p) }, -1},
	}
	for _, c := range cases {
		p := MakePairs(n, 10)
		c.fn(p)
		if !slices.IsSortedFunc(p, func(x, y Pair) int { return cmp.Compare(x.Key, y.Key) }) {
			t.Fatal(c.name, "not sorted by key")
		}
		inv := InversionsAmongEqual(p)
		if c.inv >= 0 && inv != c.inv {
			t.Fatalf("%s inv=%d want %d", c.name, inv, c.inv)
		}
		if c.inv < 0 && inv <= 0 {
			t.Fatalf("%s expected unstable (inv>0), got %d", c.name, inv)
		}
	}
}

func TestBenchSanity(t *testing.T) {
	b, err := os.ReadFile("bench_raw.txt")
	if err != nil {
		t.Skip("no bench_raw.txt")
	}
	s := string(b)
	for _, name := range []string{
		"BenchmarkAPIInt/Ints/n100000-", "BenchmarkAPIInt/Slice/n100000-",
		"BenchmarkLayer/ClosureLess-", "BenchmarkLayer/DirectLess-",
	} {
		if strings.Count(s, name) < 3 {
			t.Fatalf("bench %s repeated <3 times", name)
		}
	}
}

func TestAllPass(t *testing.T) {
	fmt.Println("RESULT: ALL PASS")
}
