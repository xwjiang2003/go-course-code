package ds09queue

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

var traceLine = regexp.MustCompile(`^ops=(\d+) slide=(\d+) realloc=(\d+) end_cap=(\d+)$`)
var ringLine = regexp.MustCompile(`^ops=(\d+) buf_addr_changes=(\d+) cap=(\d+)`)
var benchLine = regexp.MustCompile(`^(Benchmark\w+)-\d+\s+\d+\s+([\d.]+)\s+ns/op\s+\d+\s+B/op\s+\d+\s+allocs/op$`)

func median(vals []float64) float64 {
	sort.Float64s(vals)
	n := len(vals)
	if n%2 == 1 {
		return vals[n/2]
	}
	return (vals[n/2-1] + vals[n/2]) / 2
}

func readBench(t *testing.T) map[string][]float64 {
	t.Helper()
	raw, err := os.ReadFile("bench_raw.txt")
	if err != nil {
		t.Fatalf("读 bench_raw.txt: %v", err)
	}
	out := map[string][]float64{}
	for _, line := range strings.Split(string(raw), "\n") {
		m := benchLine.FindStringSubmatch(strings.TrimSpace(line))
		if m != nil {
			var ns float64
			fmt.Sscanf(m[2], "%f", &ns)
			out[m[1]] = append(out[m[1]], ns)
		}
	}
	return out
}

func TestTraceRingReuse(t *testing.T) {
	raw := TraceAll()
	for _, line := range strings.Split(raw, "\n") {
		m := traceLine.FindStringSubmatch(strings.TrimSpace(line))
		if m != nil {
			var ops, slide, realloc, endCap int
			fmt.Sscanf(line, "ops=%d slide=%d realloc=%d end_cap=%d", &ops, &slide, &realloc, &endCap)
			if ops != 24 || realloc != 3 {
				t.Fatalf("naive 稳态轨迹不符: ops=%d realloc=%d (期望 24 / 3)", ops, realloc)
			}
			continue
		}
		m = ringLine.FindStringSubmatch(strings.TrimSpace(line))
		if m != nil {
			var ops, changed, capN int
			fmt.Sscanf(line, "ops=%d buf_addr_changes=%d cap=%d", &ops, &changed, &capN)
			if changed != 0 {
				t.Fatalf("ring 底层数组地址变了 %d 次，应为 0", changed)
			}
			if capN != 8 {
				t.Fatalf("ring 容量 %d，应为 8", capN)
			}
		}
	}
	if !strings.Contains(raw, "empty_ok=true") || !strings.Contains(raw, "full_rejected=true") ||
		!strings.Contains(raw, "overflow_rejected=true") {
		t.Fatal("满/空边界或 deque 溢出断言缺失")
	}
}

func TestBenchNumbers(t *testing.T) {
	b := readBench(t)
	med := func(name string) float64 {
		v, ok := b[name]
		if !ok || len(v) < 5 {
			t.Fatalf("benchmark %s 数据不足: %v", name, v)
		}
		return median(v)
	}

	popNaive := med("BenchmarkNaivePopOnly") // 期望 ~1.86ns
	popRing := med("BenchmarkRingPopOnly")   // 期望 ~14.35ns
	if popNaive > 5 {
		t.Fatalf("naive 单次出队 %f ns，期望 <5（q=q[1:] 应常数步、不搬移）", popNaive)
	}
	if popNaive >= popRing {
		t.Fatalf("单次出队 naive %f 应快于 ring %f（ring 要算取模）", popNaive, popRing)
	}

	s8 := med("BenchmarkNaiveSteady8") / med("BenchmarkRingSteady8")
	s1024 := med("BenchmarkNaiveSteady1024") / med("BenchmarkRingSteady1024")
	big := med("BenchmarkNaiveSteadyBig64") / med("BenchmarkRingSteadyBig64")
	if s1024 < 1.3 {
		t.Fatalf("K=1024 稳态 ring 只快 %.2f×，期望 >1.3×", s1024)
	}
	if big < 10 {
		t.Fatalf("128B 大元素 ring 只快 %.2f×，期望 >10×", big)
	}

	head := med("BenchmarkSlicePushFront") / med("BenchmarkDequePushFront")
	if head < 3 {
		t.Fatalf("头插 deque 只快 %.2f×，期望 >3×", head)
	}

	t.Logf("MEDIANS popNaive=%.2fns popRing=%.2fns K8=%.2fx K1024=%.2fx Big=%.2fx head=%0.2fx",
		popNaive, popRing, s8, s1024, big, head)
}

func TestMain(m *testing.M) {
	code := m.Run()
	if code == 0 {
		fmt.Println("RESULT: ALL PASS")
	}
	os.Exit(code)
}
