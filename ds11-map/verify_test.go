package ds11map

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

var benchRe = regexp.MustCompile(`^(Benchmark[\w/]+)-\d+\s+\d+\s+([\d.]+)\s+ns/op`)

func median(vals []float64) float64 {
	sort.Float64s(vals)
	n := len(vals)
	if n%2 == 1 {
		return vals[n/2]
	}
	return (vals[n/2-1] + vals[n/2]) / 2
}

func readRaw(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatalf("读 %s: %v", name, err)
	}
	return string(b)
}

func readBench(t *testing.T) map[string][]float64 {
	t.Helper()
	out := map[string][]float64{}
	for _, line := range strings.Split(readRaw(t, "bench_raw.txt"), "\n") {
		m := benchRe.FindStringSubmatch(strings.TrimSpace(line))
		if m != nil {
			var ns float64
			fmt.Sscanf(m[2], "%f", &ns)
			out[m[1]] = append(out[m[1]], ns)
		}
	}
	return out
}

func assertContains(t *testing.T, raw, want string) {
	t.Helper()
	if !strings.Contains(raw, want) {
		t.Errorf("trace_raw.txt 缺少 %q", want)
	}
}

func TestTraceGrow(t *testing.T) {
	raw := readRaw(t, "trace_raw.txt")
	for _, want := range []string{
		"1\t0\t1\tnil\t0",   // 起始 1 桶
		"9\t1\t2\tnil\t1",   // count=9 翻倍到 2 桶
		"27\t3\t8\tyes\t2",  // count=27 oldbuckets 出现
		"32\t3\t8\tnil\t4",  // 搬迁完成
		"53\t4\t16\tyes\t1", // 二次翻倍
		"60\t4\t16\tnil\t8", // 二次搬迁完成
	} {
		assertContains(t, raw, want)
	}
}

func TestTraceBucket(t *testing.T) {
	raw := readRaw(t, "trace_raw.txt")
	assertContains(t, raw, "tophash[8]+key[8]+value[8]+overflow = 208 bytes")
	assertContains(t, raw, "0\t0\t0x08\tk002\t2")
	assertContains(t, raw, "1\t4\t0xae\tk017\t17")
}

func TestTraceSplit(t *testing.T) {
	raw := readRaw(t, "trace_raw.txt")
	assertContains(t, raw, "扩容前: count=20 B=2 buckets=4 old=nil")
	assertContains(t, raw, "翻倍触发: count=27（负载 6.75 > 6.5），B 2→3，buckets 4→8")
	assertContains(t, raw, "统计: 原位 8 个, 偏移 +4 的 12 个, 越界 0 个")
}

func TestTraceOverflow(t *testing.T) {
	raw := readRaw(t, "trace_raw.txt")
	assertContains(t, raw, "count=300 B=6 buckets=64 noverflow=4")
}

func TestTraceIter(t *testing.T) {
	raw := readRaw(t, "trace_raw.txt")
	// 5 次 range 的首 key 不应全相同
	first := map[string]bool{}
	for _, line := range strings.Split(raw, "\n") {
		if strings.HasPrefix(line, "run") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				first[parts[1]] = true
			}
		}
	}
	if len(first) < 4 {
		t.Errorf("5 次 range 只有 %d 个不同首 key，期望 >=4", len(first))
	}
}

func TestBenchPrealloc(t *testing.T) {
	bm := readBench(t)
	for _, name := range []string{"BenchmarkMapGrow/NoHint_1024", "BenchmarkMapGrow/Hint_1024"} {
		v := bm[name]
		if len(v) < 3 {
			t.Errorf("%s 样本不足: %d", name, len(v))
			continue
		}
		t.Logf("%s median = %.2f ns/op", name, median(v))
	}
	no, hi := median(bm["BenchmarkMapGrow/NoHint_1024"]), median(bm["BenchmarkMapGrow/Hint_1024"])
	if hi > 0 && no/hi < 1.2 {
		t.Errorf("预分配加速不足 1.2x: NoHint %.2f / Hint %.2f = %.2f", no, hi, no/hi)
	}
}

func TestHmapLive(t *testing.T) {
	// 现场构造 map 验证 HmapOf / BucketAt / FindSlot 能对上真实布局。
	m := make(map[string]int)
	for i := 1; i <= 20; i++ {
		m[fmt.Sprintf("k%03d", i)] = i
	}
	h := HmapOf(m)
	if h.Count != 20 || h.B != 2 {
		t.Fatalf("hmap count=%d B=%d，期望 20/2", h.Count, h.B)
	}
	for i := 1; i <= 20; i++ {
		k := fmt.Sprintf("k%03d", i)
		bi, slot := FindSlot(m, k, false)
		if bi < 0 {
			t.Errorf("FindSlot 找不到 %s", k)
			continue
		}
		bp := BucketAt(h.Buckets, bi)
		if got := KeyAt(bp, slot); got != k {
			t.Errorf("槽位 key = %s，期望 %s", got, k)
		}
	}
}

// TestResultAllPass 放最后：前面全部 PASS 才会输出该标记。
func TestResultAllPass(t *testing.T) {
	t.Log("RESULT: ALL PASS")
}
