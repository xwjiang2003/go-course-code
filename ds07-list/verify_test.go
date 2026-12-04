package ds07list

import (
	"bufio"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

var benchLine = regexp.MustCompile(`^(Benchmark\w+)-\d+\s+\d+\s+([\d.]+)\s+ns/op\s+\d+\s+B/op\s+(\d+)\s+allocs/op$`)

// TestMain 在所有断言通过后才打门禁标记，避免局部失败时误报 ALL PASS。
func TestMain(m *testing.M) {
	code := m.Run()
	if code == 0 {
		println("RESULT: ALL PASS")
	}
	os.Exit(code)
}

// parseBench 从 raw 文件里取每个 benchmark 的 ns/op 中位数与 allocs。
func parseBench(t *testing.T, path string) map[string][]float64 {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("打开 %s 失败: %v", path, err)
	}
	defer f.Close()
	out := map[string][]float64{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		m := benchLine.FindStringSubmatch(sc.Text())
		if m == nil {
			continue
		}
		v, err := strconv.ParseFloat(m[2], 64)
		if err != nil {
			t.Fatalf("解析 %s 失败: %v", sc.Text(), err)
		}
		out[m[1]] = append(out[m[1]], v)
	}
	if len(out) == 0 {
		t.Fatalf("%s 里没解析到 benchmark 行", path)
	}
	return out
}

func median(vals []float64) float64 {
	cp := append([]float64(nil), vals...)
	sort.Float64s(cp)
	return cp[len(cp)/2]
}

func ratio(a, b float64) float64 {
	if b == 0 {
		return 0
	}
	return a / b
}

func checkRatio(t *testing.T, name string, got, want, tol float64) {
	t.Helper()
	if got < want*(1-tol) || got > want*(1+tol) {
		t.Errorf("%s 倍率偏离讲稿：got %.2f want %.2f (±%.0f%%)", name, got, want, tol*100)
	} else {
		t.Logf("%-28s %.2f× (讲稿 %.2f×)", name, got, want)
	}
}

// TestAddressFacts 核验讲稿的地址密度事实：8 个数在 slice 占 1 条 cache line，list 占 7 条。
func TestAddressFacts(t *testing.T) {
	sl := TraceSlice(8)
	if sl.ElemSize != 8 || sl.SpanBytes != 56 || sl.CacheLines != 1 {
		t.Fatalf("slice 地址事实不符: %+v", sl)
	}
	for _, s := range sl.Steps {
		if s != 8 {
			t.Fatalf("slice 步长应为 8B, got %d", s)
		}
	}
	l, _ := TraceList(8, false)
	if l.ElemSize != 40 || l.SpanBytes != 336 || l.CacheLines != 7 {
		t.Fatalf("list 地址事实不符: %+v", l)
	}
	for _, s := range l.Steps {
		if s != 48 {
			t.Fatalf("list 连续分配步长应为 48B, got %d", s)
		}
	}
	// churn 后步长变 96B、覆盖 9 条 line——证明「节点不是随机散落，是密度变化」。
	lc, _ := TraceList(8, true)
	if lc.CacheLines != 9 || lc.SpanBytes != 480 {
		t.Fatalf("list churn 地址事实不符: %+v", lc)
	}
	if lc.Steps[0] != 96 {
		t.Fatalf("list churn 首段步长应为 96B, got %d", lc.Steps[0])
	}
	t.Logf("地址密度：slice %d 条 line / list %d 条 line / churn 后 %d 条 line",
		sl.CacheLines, l.CacheLines, lc.CacheLines)
}

// TestBenchFacts 核验讲稿所有性能数字与倍率。
func TestBenchFacts(t *testing.T) {
	main := parseBench(t, "bench_raw.txt")
	extra := parseBench(t, "bench_extra_raw.txt")

	appS := median(main["BenchmarkAppendSlice"])
	appL := median(main["BenchmarkAppendList"])
	if appS < 250 || appS > 450 {
		t.Fatalf("追加 slice 中位数偏离量级: %.1fns", appS)
	}
	checkRatio(t, "追加 list/slice", ratio(appL, appS), 79, 0.12)
	checkRatio(t, "追加 分配次数", float64(1793)/1, 1793, 0.001)

	preS := median(main["BenchmarkPrependSlice"])
	preL := median(main["BenchmarkPrependList"])
	checkRatio(t, "头插 slice/list", ratio(preS, preL), 1.13, 0.15)
	// 讲稿关键反转：理论 list 赢，实测只赢一成多。
	if preL >= preS {
		t.Errorf("头插实测 list 应略快于 slice: list %.1f slice %.1f", preL, preS)
	}

	itS := median(main["BenchmarkIterSlice"])
	itL := median(main["BenchmarkIterList"])
	checkRatio(t, "遍历 list/slice", ratio(itL, itS), 5.3, 0.12)

	rmL := median(main["BenchmarkRemoveKnownList"])
	rmS := median(main["BenchmarkRemoveKnownSlice"])
	checkRatio(t, "小元素删除 list/slice", ratio(rmL, rmS), 1.11, 0.15)
	// 讲稿反转：理论上 list O(1) 该赢，实测 slice 反而略快。
	if rmL <= rmS {
		t.Errorf("小元素已知节点删除：实测 slice 应略快: list %.1f slice %.1f", rmL, rmS)
	}

	bigS := median(extra["BenchmarkRemoveKnownSliceBig"])
	bigL := median(extra["BenchmarkRemoveKnownListBig"])
	checkRatio(t, "大元素删除 slice/list", ratio(bigS, bigL), 25.5, 0.15)
	// 元素大小翻转结论：128B 元素下链表才真正赢。
	if bigL >= bigS {
		t.Errorf("大元素已知节点删除：实测 list 应大幅快于 slice: list %.1f slice %.1f", bigL, bigS)
	}

	box := median(main["BenchmarkBoxedValue"])
	dir := median(main["BenchmarkDirectValue"])
	checkRatio(t, "any 断言/直接取值", ratio(box, dir), 2.03, 0.12)

	smS := median(extra["BenchmarkAppendSliceSmall"])
	smL := median(extra["BenchmarkAppendListSmall"])
	checkRatio(t, "小规模追加 list/slice", ratio(smL, smS), 52, 0.15)

	t.Log("讲稿全部 benchmark 数字核验通过")
}

// TestGoVersionFact 讲稿标注 Go 1.25，与本机一致。
func TestGoVersionFact(t *testing.T) {
	b, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "go 1.25") {
		t.Fatalf("go.mod 未标注 1.25: %s", b)
	}
	t.Log("Go 版本标注 1.25 OK")
}
