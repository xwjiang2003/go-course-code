package ds06append

import (
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// TestCapSequenceFacts 核验讲稿中的 cap 序列事实。
func TestCapSequenceFacts(t *testing.T) {
	intCaps := FormatCaps(CapSequence(0, 1300))
	want := "0,4,8,16,32,64,128,256,512,848,1280,1792"
	if intCaps != want {
		t.Fatalf("[]int cap 序列不符：got %s want %s", intCaps, want)
	}

	byteCaps := FormatCaps(CapSequenceByte(0, 1300))
	wantByte := "0,32,64,128,256,512,896,1408"
	if byteCaps != wantByte {
		t.Fatalf("[]byte cap 序列不符：got %s want %s", byteCaps, wantByte)
	}

	pairCaps := FormatCaps(CapSequencePair(0, 1300))
	wantPair := "0,2,4,8,16,32,64,128,256,512,848,1280,1792"
	if pairCaps != wantPair {
		t.Fatalf("[]Pair cap 序列不符：got %s want %s", pairCaps, wantPair)
	}

	t.Logf("讲稿数字核对：[]int %s；[]byte %s", intCaps, byteCaps)
}

// TestThreshold256 核验 256 阈值：256 之前翻倍，之后公式增长。
func TestThreshold256(t *testing.T) {
	cases := []struct{ old, want int }{
		{1, 2}, {2, 4}, {128, 256}, {255, 510},
		{256, 512}, {257, 513}, {320, 592}, {512, 832}, {1024, 1472},
	}
	for _, c := range cases {
		if got := NextCapModel(c.old+1, c.old); got != c.want {
			t.Errorf("nextslicecap(old=%d): got %d want %d", c.old, got, c.want)
		}
	}
	// 讲稿关键反转：512 时公式给 832，roundupsize 后实测 848。
	if model := NextCapModel(513, 512); model != 832 {
		t.Fatalf("512 的公式值应为 832，got %d", model)
	}
	actual := CapSequence(0, 1300)
	found := false
	for _, c := range actual {
		if c == 848 {
			found = true
		}
	}
	if !found {
		t.Fatal("讲稿声称 roundupsize 把 832 吸到 848，实测序列里没有 848")
	}
}

// TestBatchAppendGate 核验判定门①：一次 append 多元素直接返回 newLen。
func TestBatchAppendGate(t *testing.T) {
	if got := AppendOne(8, 1000); got != 1024 {
		t.Fatalf("批量 append 1000 到 cap=8，讲稿声称 newCap=1024，got %d", got)
	}
}

// TestAddrChanges 核验每次扩容底层数组地址都变化（搬家）。
func TestAddrChanges(t *testing.T) {
	r := TraceWithAddr(0, 1300)
	if len(r.Caps) != len(r.Addrs) {
		t.Fatalf("cap 与地址记录数不一致：%d vs %d", len(r.Caps), len(r.Addrs))
	}
	seen := map[uintptr]bool{}
	changes := 0
	for _, a := range r.Addrs {
		if !seen[a] {
			seen[a] = true
			changes++
		}
	}
	if changes != len(r.Caps) {
		t.Fatalf("讲稿声称每次扩容都换底层数组，cap 变化 %d 次但地址只变 %d 次", len(r.Caps), changes)
	}
	t.Logf("扩容 %d 次，底层数组地址变化 %d 次", len(r.Caps), changes)
}

// TestBenchRawFacts 解析 bench_raw.txt，核验讲稿里的性能倍率与分配次数。
func TestBenchRawFacts(t *testing.T) {
	b, err := os.ReadFile("bench_raw.txt")
	if err != nil {
		t.Fatal(err)
	}
	pat := regexp.MustCompile(`(Benchmark\w+)-\d+\s+\d+\s+([\d.]+) ns/op`)
	all := map[string][]float64{}
	for _, line := range strings.Split(string(b), "\n") {
		m := pat.FindStringSubmatch(line)
		if m != nil {
			v, _ := strconv.ParseFloat(m[2], 64)
			all[m[1]] = append(all[m[1]], v)
		}
	}
	median := func(k string) float64 {
		v := all[k]
		if len(v) < 5 {
			t.Fatalf("%s 实测不足 5 轮：%d", k, len(v))
		}
		sorted := append([]float64(nil), v...)
		sort.Float64s(sorted)
		return sorted[len(sorted)/2]
	}
	np1, p1 := median("BenchmarkNoPrealloc1000"), median("BenchmarkPrealloc1000")
	np10, p10 := median("BenchmarkNoPrealloc10000"), median("BenchmarkPrealloc10000")
	batch, loop := median("BenchmarkAppendBatch"), median("BenchmarkAppendLoop")

	if np1/p1 < 10 {
		t.Fatalf("讲稿声称追加 1000 不预分配慢一个数量级，实测 %.2fx", np1/p1)
	}
	if np10/p10 < 3 {
		t.Fatalf("讲稿声称追加 10000 慢 3 倍以上，实测 %.2fx", np10/p10)
	}
	if batch/loop > 0.6 {
		t.Fatalf("讲稿声称批量 append 明显快于逐个，实测比值 %.2f", batch/loop)
	}
	t.Logf("1000: %.0f vs %.0f ns (%.1fx)；10000: %.0f vs %.0f ns (%.1fx)；批量/逐个 %.0f/%.0f ns",
		np1, p1, np1/p1, np10, p10, np10/p10, batch, loop)
}

// TestMain 输出门禁结果。
func TestMain(m *testing.M) {
	code := m.Run()
	if code == 0 {
		println("RESULT: ALL PASS —— ds06 讲稿全部代码事实核验通过")
	}
	os.Exit(code)
}
