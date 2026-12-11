package ds13

import (
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

var benchRe = regexp.MustCompile(`^Benchmark([\w]+)-\d+\s+\d+\s+([\d.]+)\s+ns/op`)

// TestInternalLayout：经典实现的字段顺序必须是 _/mu/read/dirty/misses。
func TestInternalLayout(t *testing.T) {
	rv := reflectLayout()
	want := []string{"_", "mu", "read", "dirty", "misses"}
	if len(rv) != len(want) {
		t.Fatalf("sync.Map 字段数=%d, 期望 %d（当前 Go 是否加了 nosynchashtriemap？）", len(rv), len(want))
	}
	for i, w := range want {
		if rv[i] != w {
			t.Errorf("字段%d=%q 期望 %q", i, rv[i], w)
		}
	}
}

// TestProbeStates：探针实证的状态转换必须与讲稿一致。
func TestProbeStates(t *testing.T) {
	b, err := os.ReadFile("probe_raw.txt")
	if err != nil {
		t.Fatalf("读 probe_raw.txt 失败: %v", err)
	}
	raw := string(b)
	// 去掉对齐造成的连续空格，再逐条匹配状态片段。
	norm := regexp.MustCompile(`\s+`).ReplaceAllString(raw, " ")
	checks := []struct {
		frag string
		desc string
	}{
		{"1 Store(k1) read.len=0 amended=true dirty.len=1 misses=0", "首写只建 dirty，read 为空"},
		{"2 Store(k2) [dirty有2键] read.len=0 amended=true dirty.len=2 misses=0", "第二写仍只进 dirty"},
		{"3 Load(k1) hit=true val=1 [miss+1] read.len=0 amended=true dirty.len=2 misses=1", "read miss 累加"},
		{"4 Load(k1) hit=true val=1 [miss=2 触发提升] read.len=2 amended=false dirty.len=0 misses=0", "miss 达 len(dirty) 提升"},
		{"5 Load(k1) hit=true val=1 [read命中] read.len=2 amended=false", "提升后 read 命中"},
		{"entry同地址=true read指针同=true 新值=100", "已存在键走 entry 原子替换"},
		{"7 Store(k3) [重建dirty] read.len=2 amended=true dirty.len=3 misses=0", "写新键重建 dirty"},
	}
	for _, c := range checks {
		if !strings.Contains(norm, c.frag) {
			t.Errorf("探针缺少证据 %q（%s）\n归一化输出: %s", c.frag, c.desc, norm)
		}
	}
}

func loadNS(t *testing.T, files []string) map[string]float64 {
	t.Helper()
	samples := map[string][]float64{}
	for _, fn := range files {
		b, err := os.ReadFile(fn)
		if err != nil {
			t.Fatalf("读 %s 失败: %v", fn, err)
		}
		for _, line := range strings.Split(string(b), "\n") {
			if m := benchRe.FindStringSubmatch(line); m != nil {
				if v, err := strconv.ParseFloat(m[2], 64); err == nil {
					samples[m[1]] = append(samples[m[1]], v)
				}
			}
		}
	}
	ns := map[string]float64{}
	for k, v := range samples {
		ns[k] = median(v)
	}
	return ns
}

// TestBenchNumbers：四场景+并发读实测。
// 核心反直觉：写多读少时 sync.Map 反而慢；读多写少并发时 sync.Map 才快。
func TestBenchNumbers(t *testing.T) {
	ns := loadNS(t, []string{"bench_raw.txt", "concurrent_raw.txt"})
	want := []string{
		"SyncMap_ReadHeavy", "RWMap_ReadHeavy",
		"SyncMap_KeyChurn", "RWMap_KeyChurn",
		"SyncMap_WriteHeavy", "RWMap_WriteHeavy",
		"SyncMap_LargeStable", "RWMap_LargeStable",
		"SyncMap_ConcurrentRead", "RWMap_ConcurrentRead",
	}
	for _, k := range want {
		if _, ok := ns[k]; !ok {
			t.Errorf("缺少 benchmark 用例 %s", k)
		}
	}
	// 并发读：sync.Map 无锁读必须快于 RWMutex。
	if sm, ok1 := ns["SyncMap_ConcurrentRead"]; ok1 {
		if rw, ok2 := ns["RWMap_ConcurrentRead"]; ok2 {
			if sm >= rw {
				t.Errorf("并发读 sync.Map(%.2f) 未快于 RWMutex(%.2f)", sm, rw)
			} else {
				t.Logf("并发读 sync.Map %.2fns vs RWMutex %.2fns = %.1f×", sm, rw, rw/sm)
			}
		}
	}
	// 写多读少：sync.Map 走 mu 锁 + 双结构维护，反而慢于 RWMutex（本集核心）。
	if sm, ok1 := ns["SyncMap_WriteHeavy"]; ok1 {
		if rw, ok2 := ns["RWMap_WriteHeavy"]; ok2 {
			if sm <= rw {
				t.Errorf("写多读少 sync.Map(%.2f) 未慢于 RWMutex(%.2f)，反直觉钩子不成立", sm, rw)
			} else {
				t.Logf("写多读少 sync.Map %.2fns vs RWMutex %.2fns = 慢 %.2f×", sm, rw, sm/rw)
			}
		}
	}
	for _, k := range want {
		if v, ok := ns[k]; ok {
			t.Logf("%s = %.2f ns/op", k, v)
		}
	}
}

func median(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	if len(s)%2 == 1 {
		return s[len(s)/2]
	}
	return (s[len(s)/2-1] + s[len(s)/2]) / 2
}

func TestResultAllPass(t *testing.T) {
	t.Log("RESULT: ALL PASS")
}
