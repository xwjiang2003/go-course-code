package ds08stack

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

var benchLine = regexp.MustCompile(`^(Benchmark\w+)-\d+\s+\d+\s+([\d.]+)\s+ns/op\s+\d+\s+B/op\s+(\d+)\s+allocs/op$`)

type benchStat struct {
	ns    float64
	alloc int
}

func medians(path string) (map[string]benchStat, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	samples := map[string][]float64{}
	allocs := map[string][]int{}
	for _, line := range strings.Split(string(b), "\n") {
		m := benchLine.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil {
			continue
		}
		ns, _ := strconv.ParseFloat(m[2], 64)
		al, _ := strconv.Atoi(m[3])
		samples[m[1]] = append(samples[m[1]], ns)
		allocs[m[1]] = append(allocs[m[1]], al)
	}
	out := map[string]benchStat{}
	for name, xs := range samples {
		sort.Float64s(xs)
		as := append([]int{}, allocs[name]...)
		sort.Ints(as)
		out[name] = benchStat{ns: xs[len(xs)/2], alloc: as[len(as)/2]}
	}
	return out, nil
}

func mustHave(t *testing.T, m map[string]benchStat, name string) benchStat {
	t.Helper()
	v, ok := m[name]
	if !ok {
		t.Fatalf("benchmark %s 缺失", name)
	}
	return v
}

func TestArrayBeatsLinked(t *testing.T) {
	m, err := medians("bench_raw.txt")
	if err != nil {
		t.Fatal(err)
	}
	arr := mustHave(t, m, "BenchmarkPushPopArray")
	linked := mustHave(t, m, "BenchmarkPushPopLinked")
	if arr.alloc != 0 {
		t.Fatalf("数组栈应零分配，实际 %d allocs", arr.alloc)
	}
	if linked.alloc != stackN {
		t.Fatalf("链式栈应每轮 %d 次分配，实际 %d", stackN, linked.alloc)
	}
	ratio := linked.ns / arr.ns
	if ratio < 5 {
		t.Fatalf("数组栈应显著快于链式栈，实际只有 %.2f 倍", ratio)
	}
	fmt.Printf("数组栈 %.0fns/0 allocs vs 链式栈 %.0fns/%d allocs → 快 %.1f 倍\n",
		arr.ns, linked.ns, linked.alloc, ratio)
}

func TestEscapeCost(t *testing.T) {
	m, err := medians("bench_raw.txt")
	if err != nil {
		t.Fatal(err)
	}
	vn := mustHave(t, m, "BenchmarkValueNoEscape")
	ve := mustHave(t, m, "BenchmarkValueEscapes")
	sn := mustHave(t, m, "BenchmarkStructNoEscape")
	se := mustHave(t, m, "BenchmarkStructEscapes")
	if vn.alloc != 0 || sn.alloc != 0 {
		t.Fatalf("留栈版本应零分配：value=%d struct=%d", vn.alloc, sn.alloc)
	}
	if ve.alloc != 1 || se.alloc != 1 {
		t.Fatalf("逃逸版本应各 1 次分配：value=%d struct=%d", ve.alloc, se.alloc)
	}
	if ve.ns/vn.ns < 10 || se.ns/sn.ns < 10 {
		t.Fatalf("逃逸代价应显著：value %.1fx, struct %.1fx", ve.ns/vn.ns, se.ns/sn.ns)
	}
	fmt.Printf("留栈 %.2fns/0 allocs → 逃逸 %.2fns/1 alloc（%.0f 倍）；结构体 %.0f 倍\n",
		vn.ns, ve.ns, ve.ns/vn.ns, se.ns/sn.ns)
}

func TestRecurseGrowth(t *testing.T) {
	m, err := medians("bench_raw.txt")
	if err != nil {
		t.Fatal(err)
	}
	a := mustHave(t, m, "BenchmarkRecurse8")
	b := mustHave(t, m, "BenchmarkRecurse64")
	c := mustHave(t, m, "BenchmarkRecurse256")
	if !(a.ns < b.ns && b.ns < c.ns) {
		t.Fatalf("递归耗时应随深度增长：%.1f / %.1f / %.1f", a.ns, b.ns, c.ns)
	}
	if a.alloc != 0 || b.alloc != 0 || c.alloc != 0 {
		t.Fatal("递归压栈不应产生堆分配")
	}
	fmt.Printf("递归 8/64/256 层：%.1f / %.1f / %.1f ns，均 0 分配\n", a.ns, b.ns, c.ns)
}

func TestEscapeOutput(t *testing.T) {
	b, err := os.ReadFile("escape_raw.txt")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if strings.Count(s, "moved to heap") < 2 {
		t.Fatal("编译器输出里应有至少 2 处 moved to heap")
	}
	if strings.Count(s, "escapes to heap") < 6 {
		t.Fatal("编译器输出里应有至少 6 处 escapes to heap")
	}
	for _, name := range []string{"EscapeReturnPtr", "EscapeClosure", "EscapeIface", "EscapeSlice", "EscapeStructPtr"} {
		if !strings.Contains(s, name) {
			t.Fatalf("逃逸输出缺少样本 %s", name)
		}
	}
	fmt.Printf("逃逸输出：%d 处 moved to heap，%d 处 escapes to heap，5 类样本齐全\n",
		strings.Count(s, "moved to heap"), strings.Count(s, "escapes to heap"))
}

func TestTraceGrowth(t *testing.T) {
	b, err := os.ReadFile("trace_raw.txt")
	if err != nil {
		t.Fatal(err)
	}
	var prev int
	var vals []int
	for _, line := range strings.Split(string(b), "\n") {
		parts := strings.Split(strings.TrimSpace(line), ",")
		if len(parts) != 2 || parts[0] == "depth" {
			continue
		}
		n, e1 := strconv.Atoi(parts[0])
		v, e2 := strconv.Atoi(parts[1])
		if e1 != nil || e2 != nil {
			continue
		}
		if n > 1 && v <= prev {
			t.Fatalf("traceback 长度应随递归深度增长：depth=%d prev=%d cur=%d", n, prev, v)
		}
		prev = v
		vals = append(vals, v)
	}
	if len(vals) < 8 {
		t.Fatalf("trace 样本不足：%d", len(vals))
	}
	fmt.Printf("递归深度 1→128，traceback 文本 %d→%d 字节（帧数间接度量，非栈大小）\n", vals[0], vals[len(vals)-1])
}

func TestMain(m *testing.M) {
	code := m.Run()
	if code == 0 {
		fmt.Println("RESULT: ALL PASS")
	}
	os.Exit(code)
}
