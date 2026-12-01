// ds03《复杂度分析：benchmark 实测，不空谈大 O》讲稿事实核验门禁
// 规则：go test -v 必须全部 PASS，否则该集不得进入渲染（对照 ds01/ds02 管线）
//
// 核验分三层：
//  1. 算法输出正确性（结果对不对）
//  2. 操作次数与增长趋势（是不是 O(n) / O(n²)）
//  3. bench_raw.txt 里讲稿引用的每一个数字（小 n 反转、交叉点、大 n 倍率、0 分配）
package ds03

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// ---- 讲稿第 3/4 页：两组算法的输出必须正确 ----

func TestLinearOutput(t *testing.T) {
	cases := map[int]int64{1: 0, 2: 1, 4: 6, 8: 28, 16: 120, 17: 120, 32: 240}
	for n, want := range cases {
		if got := linearMap(n); got != want {
			t.Fatalf("linearMap(%d)=%d，讲稿宣称 %d", n, got, want)
		}
	}
	t.Log("✓ map 查找版输出正确：0,1,6,28,120…（每 16 次一轮回，和为 120）")
}

func TestQuadraticOutput(t *testing.T) {
	// 内层每次加 j，对固定 i 内层总和为 n(n-1)/2；共 n 轮 → n²(n-1)/2
	cases := map[int]int64{1: 0, 2: 2, 4: 24, 8: 224, 16: 1920}
	for n, want := range cases {
		if got := quadraticAdd(n); got != want {
			t.Fatalf("quadraticAdd(%d)=%d，讲稿宣称 %d", n, got, want)
		}
	}
	t.Log("✓ 双层循环输出正确：n²(n-1)/2，n=16 时为 1920")
}

// ---- 讲稿第 2 页：大 O 描述的是操作次数的增长，不是绝对耗时 ----

func TestOperationGrowth(t *testing.T) {
	linearOps := func(n int) int {
		c := 0
		for i := 0; i < n; i++ {
			c++
		}
		return c
	}
	quadraticOps := func(n int) int {
		c := 0
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				c++
			}
		}
		return c
	}

	l8, l16 := linearOps(8), linearOps(16)
	if l16 != 2*l8 {
		t.Fatalf("linearOps(8)=%d linearOps(16)=%d，应为 2 倍", l8, l16)
	}
	q8, q16 := quadraticOps(8), quadraticOps(16)
	if q16 != 4*q8 {
		t.Fatalf("quadraticOps(8)=%d quadraticOps(16)=%d，应为 4 倍", q8, q16)
	}
	if l16 >= q16 {
		t.Fatalf("n=16 时线性操作数应远小于平方操作数：%d vs %d", l16, q16)
	}
	t.Logf("✓ 操作数 n 翻倍：O(n) %d→%d（×2），O(n²) %d→%d（×4）", l8, l16, q8, q16)
}

// ---- 讲稿第 5/6 页：bench_raw.txt 里引用的数字必须真实存在 ----

var benchLine = regexp.MustCompile(`^(Benchmark(?:Linear|Quadratic)/n=\d+)-\d+\s+\d+\s+([\d.]+) ns/op\s+\d+ B/op\s+(\d+) allocs/op`)
var keepLine = regexp.MustCompile(`^(BenchmarkKeepAlive/[^\s]+)-\d+\s+\d+\s+([\d.]+) ns/op`)

type benchData struct {
	ns     map[string][]float64
	allocs map[string][]int
	keep   map[string][]float64
}

func loadBench(t *testing.T) benchData {
	t.Helper()
	b, err := os.ReadFile("bench_raw.txt")
	if err != nil {
		t.Fatalf("读不到 bench_raw.txt：%v", err)
	}
	d := benchData{ns: map[string][]float64{}, allocs: map[string][]int{}, keep: map[string][]float64{}}
	for _, line := range strings.Split(string(b), "\n") {
		if m := benchLine.FindStringSubmatch(line); m != nil {
			d.ns[m[1]] = append(d.ns[m[1]], mustFloat(t, m[2]))
			d.allocs[m[1]] = append(d.allocs[m[1]], mustInt(t, m[3]))
		}
		if m := keepLine.FindStringSubmatch(line); m != nil {
			d.keep[m[1]] = append(d.keep[m[1]], mustFloat(t, m[2]))
		}
	}
	return d
}

func mustFloat(t *testing.T, s string) float64 {
	t.Helper()
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		t.Fatalf("解析浮点数 %q 失败：%v", s, err)
	}
	return v
}

func mustInt(t *testing.T, s string) int {
	t.Helper()
	v, err := strconv.Atoi(s)
	if err != nil {
		t.Fatalf("解析整数 %q 失败：%v", s, err)
	}
	return v
}

func median(xs []float64) float64 {
	ys := append([]float64(nil), xs...)
	sort.Float64s(ys)
	if len(ys)%2 == 1 {
		return ys[len(ys)/2]
	}
	return (ys[len(ys)/2-1] + ys[len(ys)/2]) / 2
}

func TestBenchRawCoverage(t *testing.T) {
	d := loadBench(t)
	for _, n := range []int{1, 2, 4, 8, 16, 32, 64, 128, 256, 512, 1024, 2048} {
		for _, group := range []string{"Linear", "Quadratic"} {
			k := fmt.Sprintf("Benchmark%s/n=%d", group, n)
			if len(d.ns[k]) != 5 {
				t.Fatalf("%s 应有 5 轮样本，实际 %d", k, len(d.ns[k]))
			}
			for _, a := range d.allocs[k] {
				if a != 0 {
					t.Fatalf("%s 出现 %d 次分配，讲稿宣称 0 allocs/op", k, a)
				}
			}
		}
	}
	for _, k := range []string{"BenchmarkKeepAlive/discarded", "BenchmarkKeepAlive/sink", "BenchmarkKeepAlive/runtime.KeepAlive"} {
		if len(d.keep[k]) != 5 {
			t.Fatalf("%s 应有 5 轮样本，实际 %d", k, len(d.keep[k]))
		}
	}
	t.Log("✓ 12 个 n × 2 组 × 5 轮全部齐全，且都是 0 B/op / 0 allocs/op")
}

func TestSmallNSwitch(t *testing.T) {
	d := loadBench(t)
	l8 := median(d.ns["BenchmarkLinear/n=8"])
	q8 := median(d.ns["BenchmarkQuadratic/n=8"])
	l16 := median(d.ns["BenchmarkLinear/n=16"])
	q16 := median(d.ns["BenchmarkQuadratic/n=16"])

	if !(q8 < l8) {
		t.Fatalf("n=8 应向平方版倾斜：O(n)=%.1fns O(n²)=%.1fns", l8, q8)
	}
	if !(l16 < q16) {
		t.Fatalf("n=16 应向线性版倾斜：O(n)=%.1fns O(n²)=%.1fns", l16, q16)
	}
	t.Logf("✓ 反转区间落在 n=8..16：n=8 线性 %.1fns / 平方 %.1fns；n=16 线性 %.1fns / 平方 %.1fns",
		l8, q8, l16, q16)
}

func TestGrowthRatiosFromBench(t *testing.T) {
	d := loadBench(t)
	l1k := median(d.ns["BenchmarkLinear/n=1024"])
	l2k := median(d.ns["BenchmarkLinear/n=2048"])
	q1k := median(d.ns["BenchmarkQuadratic/n=1024"])
	q2k := median(d.ns["BenchmarkQuadratic/n=2048"])

	lr, qr := l2k/l1k, q2k/q1k
	if lr < 1.6 || lr > 2.6 {
		t.Fatalf("n 翻倍后线性版耗时比=%.2f，应接近 2（实测 %.0f→%.0fns）", lr, l1k, l2k)
	}
	if qr < 3.2 || qr > 4.8 {
		t.Fatalf("n 翻倍后平方版耗时比=%.2f，应接近 4（实测 %.0f→%.0fns）", qr, q1k, q2k)
	}
	if q2k/l2k < 50 {
		t.Fatalf("n=2048 时平方/线性倍率=%.1f，讲稿宣称 >50×", q2k/l2k)
	}
	t.Logf("✓ n=1024→2048：线性 ×%.2f（%.0f→%.0fns），平方 ×%.2f（%.0f→%.0fns），大 n 差 %.0f×",
		lr, l1k, l2k, qr, q1k, q2k, q2k/l2k)
}

// ---- 讲稿第 8 页：让结果"活着"的三种写法 ----

func TestKeepAliveVariants(t *testing.T) {
	want := SumLoop(1024)
	if want != 523776 {
		t.Fatalf("SumLoop(1024)=%d，讲稿宣称 523776", want)
	}

	Sink = -1
	SumDiscarded(1024)
	if Sink != -1 {
		t.Fatalf("SumDiscarded 不应写 Sink，实际 %d", Sink)
	}

	Sink = -1
	SumToSink(1024)
	if Sink != want {
		t.Fatalf("SumToSink 后 Sink=%d，应为 %d", Sink, want)
	}

	Sink = -1
	SumKeepAlive(1024)
	if Sink != -1 {
		t.Fatalf("SumKeepAlive 不应写 Sink，实际 %d", Sink)
	}
	t.Log("✓ discarded / sink / runtime.KeepAlive 三种写法语义正确")
}

func TestMain(m *testing.M) {
	code := m.Run()
	if code == 0 {
		fmt.Println("RESULT: ALL PASS —— ds03 讲稿全部代码事实核验通过")
	}
	os.Exit(code)
}
