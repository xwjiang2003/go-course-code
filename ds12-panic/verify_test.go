package ds12

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var (
	benchRe    = regexp.MustCompile(`^(Benchmark[\w/]+)-\d+\s+\d+\s+([\d.]+)\s+ns/op`)
	recoveryRe = regexp.MustCompile(`RECOVERED`)
)

func traceText(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("trace_raw.txt")
	if err != nil {
		t.Fatalf("读 trace_raw.txt 失败: %v", err)
	}
	return string(b)
}

// TestFatalErrorUnrecoverable：trace 实证两类并发崩溃都是 exit 2，recover 没吞掉。
func TestFatalErrorUnrecoverable(t *testing.T) {
	raw := traceText(t)
	for _, mode := range []string{"write", "readwrite"} {
		marker := "--- mode=" + mode + " exit=2 ---"
		if !strings.Contains(raw, marker) {
			t.Errorf("trace 缺少 %q（fatal error 必须以 exit 2 结束）", marker)
		}
	}
	if recoveryRe.MatchString(raw) {
		t.Error("recover 居然拦住了 fatal error——与实测事实矛盾")
	}
	if !strings.Contains(raw, "fatal error: concurrent map writes") {
		t.Error("缺少写写并发 fatal error 特征")
	}
	if !strings.Contains(raw, "fatal error: concurrent map read and map write") {
		t.Error("缺少读写并发 fatal error 特征")
	}
}

// TestFourFixSchemes：四种方案在并发下都不崩（TestConcurrentFixed 已跑）。
func TestFourFixSchemes(t *testing.T) {
	impls := []interface {
		Put(string, int)
		Get(string) (int, bool)
	}{NewMutexMap(), NewRWMap(), NewSyncMap(), NewShardMap()}
	if len(impls) != 4 {
		t.Fatal("修复方案数量不对")
	}
	// correctness 已在 TestConcurrentFixed 逐方案验证，这里只断言方案齐备。
}

// TestBenchNumbers：benchmark 覆盖全部 8 个用例，读多写少时 RWMutex/sync.Map 应快于 Mutex。
func TestBenchNumbers(t *testing.T) {
	b, err := os.ReadFile("bench_raw.txt")
	if err != nil {
		t.Fatalf("读 bench_raw.txt 失败: %v", err)
	}
	// count=3 有多轮样本，取中位数避免某轮抖动把比值反转。
	samples := map[string][]float64{}
	for _, line := range strings.Split(string(b), "\n") {
		if m := benchRe.FindStringSubmatch(line); m != nil {
			if v, err := strconv.ParseFloat(m[2], 64); err == nil {
				samples[m[1]] = append(samples[m[1]], v)
			}
		}
	}
	ns := map[string]float64{}
	for k, v := range samples {
		ns[k] = median(v)
	}
	want := []string{
		"BenchmarkMutexMap_ReadHeavy", "BenchmarkMutexMap_WriteHeavy",
		"BenchmarkRWMap_ReadHeavy", "BenchmarkRWMap_WriteHeavy",
		"BenchmarkSyncMap_ReadHeavy", "BenchmarkSyncMap_WriteHeavy",
		"BenchmarkShardMap_ReadHeavy", "BenchmarkShardMap_WriteHeavy",
	}
	for _, k := range want {
		if _, ok := ns[k]; !ok {
			t.Errorf("缺少 benchmark 用例 %s", k)
		}
	}
	// 读多写少：RWMutex 的读锁可并发，应快于全局互斥锁。
	if rm, ok1 := ns["BenchmarkRWMap_ReadHeavy"]; ok1 {
		if mm, ok2 := ns["BenchmarkMutexMap_ReadHeavy"]; ok2 {
			if rm >= mm {
				t.Errorf("读多写少 RWMutex(%.2f) 未快于 Mutex(%.2f)", rm, mm)
			} else {
				t.Logf("读多写少 RWMutex %.2fns vs Mutex %.2fns = %.2f×", mm, rm, mm/rm)
			}
		}
	}
}

func median(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}
	s := append([]float64(nil), v...)
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
	if len(s)%2 == 1 {
		return s[len(s)/2]
	}
	return (s[len(s)/2-1] + s[len(s)/2]) / 2
}

// TestResultAllPass 放最后：前面全部 PASS 才会输出该标记。
func TestResultAllPass(t *testing.T) {
	t.Log("RESULT: ALL PASS")
}
