package ds10hash

import (
	"fmt"
	"math"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

var (
	benchRe = regexp.MustCompile(`^(Benchmark\w+)-\d+\s+\d+\s+([\d.]+)\s+ns/op`)
	landRe  = regexp.MustCompile(`^key=(\S+)\s+hash=([0-9a-f]+)\s+bucket=\s*(\d+)\s+collide=(\w+)$`)
)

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
		m := benchRe.FindStringSubmatch(strings.TrimSpace(line))
		if m != nil {
			var ns float64
			fmt.Sscanf(m[2], "%f", &ns)
			out[m[1]] = append(out[m[1]], ns)
		}
	}
	return out
}

func ns(t *testing.T, bm map[string][]float64, name string) float64 {
	t.Helper()
	samples := bm[name]
	if len(samples) < 3 {
		t.Fatalf("%s 样本不足: %d", name, len(samples))
	}
	return median(samples)
}

func TestLandingCollision(t *testing.T) {
	raw := TraceLanding(12)
	// 12 个 key 落 12 个桶：key 与 val 撞 bucket 4；map 与 ptr 撞 bucket 9；slot 与 load 撞 bucket 1。
	for _, want := range []string{
		"key=key   hash=6815c86c bucket= 4 collide=false",
		"key=val   hash=9425f77c bucket= 4 collide=true",
		"key=map   hash=dfa2efb1 bucket= 9 collide=false",
		"key=ptr   hash=55764c09 bucket= 9 collide=true",
		"key=slot  hash=70954771 bucket= 1 collide=false",
		"key=load  hash=e60759e9 bucket= 1 collide=true",
	} {
		if !strings.Contains(raw, want) {
			t.Errorf("落桶 trace 缺 %q\n%s", want, raw)
		}
	}
	// 恰好 4 个 key 撞进已有桶（val、len、ptr、load）。
	if n := strings.Count(raw, "collide=true"); n != 4 {
		t.Errorf("collide=true 次数 = %d，期望 4", n)
	}
	// occupant 行必须指出正确占位者，不能全写 go。
	if !strings.Contains(raw, "↳ val 撞进 bucket 4，已 occupant=key") {
		t.Error("occupant 记录错误：val 应撞 key")
	}
	if !strings.Contains(raw, "↳ ptr 撞进 bucket 9，已 occupant=map") {
		t.Error("occupant 记录错误：ptr 应撞 map")
	}
}

func TestBirthday(t *testing.T) {
	raw := TraceCollide(12)
	// 12 桶下固定 key 序列：8 个 key 无碰撞，12 个撞 4 次，24 个撞 12 次。
	for _, want := range []string{
		"keys= 8 buckets=12 collisions=0",
		"keys=12 buckets=12 collisions=4",
		"keys=24 buckets=12 collisions=12",
	} {
		if !strings.Contains(raw, want) {
			t.Errorf("生日 trace 缺 %q\n%s", want, raw)
		}
	}
}

func TestBadHashDegenerate(t *testing.T) {
	raw := TraceBadHash()
	if !strings.Contains(raw, "occupied_buckets= 8/12 max_chain=3") {
		t.Errorf("好哈希分布不对:\n%s", raw)
	}
	if !strings.Contains(raw, "occupied_buckets= 3/12 max_chain=7") {
		t.Errorf("坏哈希退化不明显:\n%s", raw)
	}
	// 坏哈希下 12 个 key 只剩 3 种哈希值（长度 2/3/4/5/6 中实际出现 3 种）。
	used := map[uint32]bool{}
	for _, k := range demoKeys {
		used[badHash(k)] = true
	}
	if len(used) != 3 {
		t.Errorf("坏哈希值种类 = %d，期望 3", len(used))
	}
}

func TestProbingCost(t *testing.T) {
	raw := TraceProbing()
	for _, want := range []string{
		"load=0.50 keys=16 chain_avg_cmp=1.125 open_avg_probe=1.125",
		"load=0.75 keys=24 chain_avg_cmp=1.417 open_avg_probe=1.833",
		"load=1.00 keys=32 chain_avg_cmp=1.500 open_avg_probe=3.500",
	} {
		if !strings.Contains(raw, want) {
			t.Errorf("探测 trace 缺 %q\n%s", want, raw)
		}
	}
}

func TestBenchLoadFactorReversal(t *testing.T) {
	bm := readBench(t)
	c50, o50 := ns(t, bm, "BenchmarkChainGetHit50"), ns(t, bm, "BenchmarkOpenGetHit50")
	c75, o75 := ns(t, bm, "BenchmarkChainGetHit75"), ns(t, bm, "BenchmarkOpenGetHit75")
	c90, o90 := ns(t, bm, "BenchmarkChainGetHit90"), ns(t, bm, "BenchmarkOpenGetHit90")
	// 讲稿报出的中位数（ns/op，逐位对照 bench_raw.txt）。
	for _, tc := range []struct {
		name string
		got  float64
		want float64
	}{
		{"chain50", c50, 19.13}, {"open50", o50, 25.96},
		{"chain75", c75, 22.44}, {"open75", o75, 66.33},
		{"chain90", c90, 25.90}, {"open90", o90, 179.2},
	} {
		if math.Abs(tc.got-tc.want) > 0.02 {
			t.Errorf("%s 中位数 %.2f，讲稿写 %.2f（bench_raw.txt 变了需同步讲稿）", tc.name, tc.got, tc.want)
		}
	}
	// 反转主线：低负载接近，高负载开放寻址显著变慢。
	if r := o50 / c50; r < 1.2 || r > 1.55 {
		t.Errorf("负载 0.5 比值 %.2f，期望 1.2~1.55", r)
	}
	if r := o90 / c90; r < 6 || r > 8 {
		t.Errorf("负载 0.9 比值 %.2f，期望 6~8", r)
	}
	if o90/c90 < o75/c75 {
		t.Error("开放寻址劣势应随负载升高而扩大")
	}
}

func TestBadHashBench(t *testing.T) {
	bm := readBench(t)
	good, bad := ns(t, bm, "BenchmarkGoodHashGet"), ns(t, bm, "BenchmarkBadHashGet")
	if math.Abs(good-13.94) > 0.02 || math.Abs(bad-18.82) > 0.02 {
		t.Errorf("坏哈希对照中位数变了: good=%.2f bad=%.2f（讲稿写 13.94 / 18.82）", good, bad)
	}
	if bad <= good {
		t.Errorf("坏哈希应更慢: good=%.2f bad=%.2f", good, bad)
	}
}

func TestOpenAddrProbeStopsAtEmpty(t *testing.T) {
	// 讲稿事实：线性探测查不到的 key 遇到空槽即停，不扫全表。
	o := NewOpenAddr(8, fnv1a)
	o.Put("a", 1)
	o.Put("b", 2)
	_, found, probe := o.Get("not-there")
	if found || probe > 4 {
		t.Errorf("未命中探测次数 = %d，期望 ≤4（遇到空槽停）", probe)
	}
}

func TestMain(m *testing.M) {
	code := m.Run()
	if code == 0 {
		fmt.Println("RESULT: ALL PASS")
	}
	os.Exit(code)
}
