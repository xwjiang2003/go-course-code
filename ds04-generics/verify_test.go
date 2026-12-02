package ds04generics

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// TestMain 让 G1 门禁有唯一可 grep 的通过标记。
func TestMain(m *testing.M) {
	code := m.Run()
	if code == 0 {
		fmt.Println("RESULT: ALL PASS —— ds04 讲稿全部代码事实核验通过")
	}
	os.Exit(code)
}

// ---------- 1. 语义正确性：两种栈行为必须一致 ----------

func TestStackLIFOAndZeroValue(t *testing.T) {
	gi := NewStack[int](4)
	ai := NewAnyStack(4)
	for i := 0; i < 4; i++ {
		gi.Push(i)
		ai.Push(i)
	}
	if gi.Len() != 4 || ai.Len() != 4 {
		t.Fatalf("len: generic=%d any=%d", gi.Len(), ai.Len())
	}
	for want := 3; want >= 0; want-- {
		gv, gok := gi.Pop()
		av, aok := ai.Pop()
		if !gok || !aok || gv != want || av.(int) != want {
			t.Fatalf("pop want %d: generic=%d/%v any=%v/%v", want, gv, gok, av, aok)
		}
	}
	if _, ok := gi.Pop(); ok {
		t.Fatal("泛型空栈应返回 false")
	}
	if _, ok := ai.Pop(); ok {
		t.Fatal("any 空栈应返回 false")
	}
}

func TestPopClearsReference(t *testing.T) {
	// Pop 把槽位置零，避免大对象被底层数组拴住。两种实现都要做到。
	p := Pair{A: 7, B: 8}
	g := NewStack[Pair](2)
	g.Push(p)
	g.Pop()
	if got := g.data[:cap(g.data)][0]; got != (Pair{}) {
		t.Fatalf("泛型 Pop 未清零，got %+v", got)
	}
	a := NewAnyStack(2)
	a.Push(p)
	a.Pop()
	if a.data[:cap(a.data)][0] != nil {
		t.Fatalf("any Pop 未置 nil，got %v", a.data[:cap(a.data)][0])
	}
}

// ---------- 2. 装箱事实：小整数走静态表，大整数要堆分配 ----------

func TestBoxingAllocationFact(t *testing.T) {
	// 讲稿说：any 栈每次 Push 大整数要堆分配，泛型栈 Push 不分配。
	// 不能测孤立的 any(x) 表达式——编译器会把装箱+断言整体优化掉，得出假的 0 allocs。
	as := NewAnyStack(8)
	gs := NewStack[int](8)
	SinkInt = BoxedValue // 全局变量做源，阻止常量内联成静态数据
	large := testing.AllocsPerRun(1000, func() { as.Push(SinkInt); as.Pop() })
	generic := testing.AllocsPerRun(1000, func() { gs.Push(SinkInt); gs.Pop() })
	t.Logf("栈操作分配：any 大整数 %.3f allocs/次，泛型 %.3f allocs/次", large, generic)
	if large < 0.9 {
		t.Fatalf("any 栈 Push 大整数应每次分配，实测 %.3f", large)
	}
	if generic > 0.01 {
		t.Fatalf("泛型栈 Push 不应分配，实测 %.3f", generic)
	}
}

// ---------- 3. benchmark 数字必须和 bench_raw.txt 一致 ----------

var benchLine = regexp.MustCompile(`^(Benchmark\w+)-\d+\s+\d+\s+([\d.]+)\s+ns/op\s+(\d+)\s+B/op\s+(\d+)\s+allocs/op$`)

func median(vals []float64) float64 {
	sort.Float64s(vals)
	return vals[len(vals)/2]
}

func parseBench(t *testing.T) map[string]struct {
	ns    float64
	bytes int
	alloc int
} {
	t.Helper()
	raw, err := os.ReadFile("bench_raw.txt")
	if err != nil {
		t.Fatalf("读不到 bench_raw.txt: %v", err)
	}
	acc := map[string][]float64{}
	meta := map[string][2]int{}
	for _, line := range strings.Split(string(raw), "\n") {
		m := benchLine.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil {
			continue
		}
		name := m[1]
		ns, _ := strconv.ParseFloat(m[2], 64)
		b, _ := strconv.Atoi(m[3])
		a, _ := strconv.Atoi(m[4])
		acc[name] = append(acc[name], ns)
		meta[name] = [2]int{b, a}
	}
	out := map[string]struct {
		ns    float64
		bytes int
		alloc int
	}{}
	for k, v := range acc {
		if len(v) < 5 {
			t.Fatalf("%s 只有 %d 轮，应为 5 轮", k, len(v))
		}
		out[k] = struct {
			ns    float64
			bytes int
			alloc int
		}{median(v), meta[k][0], meta[k][1]}
	}
	if len(out) != 6 {
		t.Fatalf("应有 6 组 benchmark，实测 %d 组", len(out))
	}
	return out
}

func TestBenchNumbersFromRaw(t *testing.T) {
	b := parseBench(t)
	pairs := [][2]string{
		{"BenchmarkGenericInt", "BenchmarkAnyInt"},
		{"BenchmarkGenericPair", "BenchmarkAnyPair"},
		{"BenchmarkGenericString", "BenchmarkAnyString"},
	}
	for _, p := range pairs {
		g, a := b[p[0]], b[p[1]]
		ratio := a.ns / g.ns
		t.Logf("%s: 泛型 %.0f ns / any %.0f ns = %.2f×", p[0], g.ns, a.ns, ratio)
		if ratio < 3 {
			t.Fatalf("%s 泛型加速不足 3×，实测 %.2f×", p[0], ratio)
		}
		if g.alloc != 0 || g.bytes != 0 {
			t.Fatalf("%s 泛型应 0 分配，实测 %d B / %d allocs", p[0], g.bytes, g.alloc)
		}
		if a.alloc != benchN {
			t.Fatalf("%s any 应 %d 次装箱分配，实测 %d", p[0], benchN, a.alloc)
		}
	}
	// 讲稿引用 int 的 5.8× 和 Pair 的 9×，允许复跑波动但必须同量级。
	ir := b["BenchmarkAnyInt"].ns / b["BenchmarkGenericInt"].ns
	pr := b["BenchmarkAnyPair"].ns / b["BenchmarkGenericPair"].ns
	if ir < 4 || ir > 8 {
		t.Fatalf("讲稿称 int 约 5~6×，实测 %.2f×", ir)
	}
	if pr < 6 || pr > 12 {
		t.Fatalf("讲稿称 Pair 约 9×，实测 %.2f×", pr)
	}
}

// ---------- 4. 二进制体积：代价反转页的数字 ----------

func TestBinarySizeFromRaw(t *testing.T) {
	raw, err := os.ReadFile("size_raw.txt")
	if err != nil {
		t.Fatalf("读不到 size_raw.txt: %v", err)
	}
	size := map[string]int{}
	for _, line := range strings.Split(string(raw), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || !strings.HasSuffix(fields[0], ".exe") {
			continue
		}
		n, err := strconv.Atoi(fields[1])
		if err != nil {
			continue
		}
		size[fields[0]] = n
	}
	for _, k := range []string{"any.exe", "anyscale32.exe", "scale1.exe", "scale4.exe", "scale16.exe", "scale32.exe"} {
		if size[k] == 0 {
			t.Fatalf("size_raw.txt 缺 %s", k)
		}
	}
	// 32 种类型公平对照：泛型只大一点点，绝不能夸成「翻倍」。
	delta := size["scale32.exe"] - size["anyscale32.exe"]
	t.Logf("32 种类型：泛型 %d vs any %d，差 %+d 字节（%+.2f%%）",
		size["scale32.exe"], size["anyscale32.exe"], delta, float64(delta)/float64(size["anyscale32.exe"])*100)
	if delta <= 0 {
		t.Fatal("泛型实例化 32 种类型应比 any 版更大，实测不然")
	}
	if delta > size["anyscale32.exe"]/10 {
		t.Fatalf("讲稿说膨胀很小（<10%%），实测 %+d 字节", delta)
	}
	// 每多一种类型的成本应稳定增长。
	per := float64(size["scale32.exe"]-size["scale1.exe"]) / 31
	t.Logf("每种类型约 %.0f 字节", per)
	if per < 200 || per > 1200 {
		t.Fatalf("讲稿称每种约 578 字节，实测 %.0f", per)
	}
}
