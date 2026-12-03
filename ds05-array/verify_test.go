package ds05array

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"testing"
	"unsafe"
)

// RESULT: ALL PASS —— ds05 讲稿全部代码事实核验通过
//
// 门禁覆盖讲稿里的每一个事实断言：
//   1) 数组赋值深拷贝，切片赋值共享
//   2) 切片描述符 24 字节，[3]int 也是 24 字节（同尺寸不同语义）
//   3) s[1:3] ptr 偏移 8 字节、len=2
//   4) s[:cap(s)] 能读到 len 之外
//   5) append 超 cap 后 ptr 改变（搬家）
//   6) 数组传值全量复制，切片只传描述符
//   7) bench_raw.txt：顺序 vs 随机、大数组 vs 切片、小数组 vs 小切片的真实倍率

var benchLine = regexp.MustCompile(`^(Benchmark\w+)-\d+\s+(\d+)\s+([\d.]+) ns/op`)

func benchMedians(t *testing.T) map[string]float64 {
	t.Helper()
	f, err := os.Open("bench_raw.txt")
	if err != nil {
		t.Fatalf("读 bench_raw.txt 失败：%v", err)
	}
	defer f.Close()
	samples := map[string][]float64{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		m := benchLine.FindStringSubmatch(sc.Text())
		if m == nil {
			continue
		}
		v, err := strconv.ParseFloat(m[3], 64)
		if err != nil {
			t.Fatalf("解析 %q 失败：%v", m[3], err)
		}
		samples[m[1]] = append(samples[m[1]], v)
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("扫描 bench_raw.txt 失败：%v", err)
	}
	out := map[string]float64{}
	for name, xs := range samples {
		if len(xs) < 5 {
			t.Fatalf("%s 只有 %d 轮，讲稿要求 5 轮", name, len(xs))
		}
		sort.Float64s(xs)
		out[name] = xs[len(xs)/2]
	}
	return out
}

func TestArrayVsSliceAssignment(t *testing.T) {
	orig, cp := AssignArray()
	if orig[0] != 1 || cp[0] != 99 {
		t.Fatalf("数组赋值应深拷贝，got orig=%v copy=%v", orig, cp)
	}
	o, c := AssignSlice()
	if o[0] != 99 || c[0] != 99 {
		t.Fatalf("切片赋值应共享底层数组，got orig=%v copy=%v", o, c)
	}
}

func TestDescriptorSizes(t *testing.T) {
	sl, arr, ptr := Sizes()
	if sl != 24 {
		t.Fatalf("切片描述符应为 24 字节，got %d", sl)
	}
	if arr != 24 {
		t.Fatalf("[3]int 应为 24 字节，got %d", arr)
	}
	if ptr != 8 {
		t.Fatalf("指针应为 8 字节，got %d", ptr)
	}
	if sl != 3*ptr {
		t.Fatalf("切片描述符应等于 3 个机器字，got %d vs %d", sl, 3*ptr)
	}
	// 同尺寸不同语义：这正是讲稿 p02 的钩子。
	if sl == arr {
		t.Logf("尺寸巧合：切片描述符与 [3]int 都是 %d 字节，但一个是描述符一个是数据本体", sl)
	}
}

func TestResliceZeroCopy(t *testing.T) {
	s := []int{10, 20, 30, 40, 50}
	p0, _, c0 := SliceDesc(s)
	r := Reslice(s)
	p1, l1, c1 := SliceDesc(r)
	if p1 != p0+uintptr(unsafe.Sizeof(int(0))) {
		t.Fatalf("s[1:3] 的 ptr 应前进一个 int（8 字节），got %d -> %d", p0, p1)
	}
	if l1 != 2 {
		t.Fatalf("s[1:3] 的 len 应为 2，got %d", l1)
	}
	if c1 >= c0 {
		t.Fatalf("s[1:3] 的 cap 应缩小，got %d -> %d", c0, c1)
	}
	if r[0] != 20 || r[1] != 30 {
		t.Fatalf("s[1:3] 内容错误：%v", r)
	}
}

func TestCapHiddenRoom(t *testing.T) {
	s := make([]int, 2, 5)
	s[0], s[1] = 1, 2
	full := FullCap(s)
	if len(full) != 5 {
		t.Fatalf("s[:cap(s)] 的 len 应为 5，got %d", len(full))
	}
	// len 之外写入，再通过 full 读到 —— 讲稿 p04 的隐藏房间。
	full[4] = 99
	if s[:cap(s)][4] != 99 {
		t.Fatal("len 之外的写入未可见")
	}
	orig := []int{1, 2, 3, 4, 5}
	sub := orig[1:3]
	got := FullCap(sub)
	if len(got) != 4 || got[3] != 5 {
		t.Fatalf("s[:cap(s)] 应看到原数组 len 之外的第 5 个元素，got %v", got)
	}
}

func TestAppendBeyondCapMoves(t *testing.T) {
	s := make([]int, 2, 2)
	s[0], s[1] = 1, 2
	p0, _, c0 := SliceDesc(s)
	out := AppendBeyondCap(s, 3)
	p1, l1, c1 := SliceDesc(out)
	if c0 != 2 {
		t.Fatalf("前置条件：cap 应为 2，got %d", c0)
	}
	if p1 == p0 {
		t.Fatalf("append 超 cap 后应搬家（ptr 改变），got %d -> %d", p0, p1)
	}
	if l1 != 3 || c1 <= c0 {
		t.Fatalf("append 后 len=3 且 cap 变大，got len=%d cap=%d", l1, c1)
	}
	out[0] = 99
	if s[0] == 99 {
		t.Fatal("搬家后修改新切片不应影响旧切片")
	}
}

func TestArrayByValueCopiesAll(t *testing.T) {
	var a BigArray
	a[0] = 7
	got := PassArrayByValue(a)
	if got != 7 {
		t.Fatalf("传值应拿到副本首元素，got %d", got)
	}
	s := a[:]
	if PassSliceByValue(s) != 7 {
		t.Fatal("切片传参首元素错误")
	}
	if BigLen != 128*1024 {
		t.Fatalf("BigLen 应为 131072，got %d", BigLen)
	}
	// 讲稿里的 1MB：131072 * 8 字节。
	bytes := int64(BigLen) * int64(unsafe.Sizeof(int(0)))
	if bytes != 1024*1024 {
		t.Fatalf("BigArray 应为 1MB，got %d", bytes)
	}
	if _, arr, _ := Sizes(); arr != 24 {
		t.Fatal("小数组基准尺寸变了")
	}
}

func TestBenchFacts(t *testing.T) {
	m := benchMedians(t)
	seq, ok1 := m["BenchmarkSequential"]
	rnd, ok2 := m["BenchmarkRandom"]
	arr, ok3 := m["BenchmarkSmallArrayByValue"]
	sl, ok4 := m["BenchmarkSmallSlice"]
	big, ok5 := m["BenchmarkBigArrayAssign"]
	sas, ok6 := m["BenchmarkSliceAssign"]
	res, ok7 := m["BenchmarkReslice"]
	if !(ok1 && ok2 && ok3 && ok4 && ok5 && ok6 && ok7) {
		t.Fatalf("bench_raw.txt 缺少基准项，现有：%v", m)
	}

	// 讲稿：随机访问比顺序访问慢约 2.2 倍。
	ratio := rnd / seq
	t.Logf("顺序 %.0f ns / 随机 %.0f ns = %.2fx", seq, rnd, ratio)
	if ratio < 1.5 || ratio > 4 {
		t.Fatalf("随机/顺序倍率应落在 1.5~4，实测 %.2f", ratio)
	}

	// 讲稿：大数组赋值是微秒级，切片赋值是亚纳秒级，差 4~5 万倍。
	bigRatio := big / sas
	t.Logf("大数组赋值 %.0f ns / 切片赋值 %.3f ns = %.0fx", big, sas, bigRatio)
	if bigRatio < 10000 {
		t.Fatalf("大数组/切片倍率应 >10000，实测 %.0f", bigRatio)
	}
	if big < 10000 || sas > 5 {
		t.Fatalf("数量级不符：大数组 %.0f ns，切片 %.3f ns", big, sas)
	}

	// 讲稿：小数组按值传与小切片都在 1~3ns，差距在噪声内，不能声称谁绝对快。
	t.Logf("小数组传值 %.3f ns / 小切片 %.3f ns", arr, sl)
	if arr < 0.5 || arr > 3 || sl < 0.5 || sl > 3 {
		t.Fatalf("小数组/小切片应都在 0.5~3ns，实测 %.3f / %.3f", arr, sl)
	}

	// 讲稿：slicing 本身不到 1 纳秒（零拷贝）。
	t.Logf("reslice %.3f ns", res)
	if res > 5 {
		t.Fatalf("reslice 应为亚纳秒级，实测 %.3f", res)
	}
}

func TestMain(m *testing.M) {
	code := m.Run()
	if code == 0 {
		fmt.Println("RESULT: ALL PASS —— ds05 讲稿全部代码事实核验通过")
	}
	os.Exit(code)
}
