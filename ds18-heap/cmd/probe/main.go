// probe 输出本集全部上屏数字。口径诚实：10 亿只做外推并明确标注，不虚报跑过。
package main

import (
	"fmt"
	"math"
	"sort"
	"time"

	h "ds18-heap"
)

// xorshift：可复现的确定性伪随机，保证 raw 每次一致。
type rng struct{ s uint64 }

func (r *rng) next() uint64 {
	x := r.s
	x ^= x << 13
	x ^= x >> 7
	x ^= x << 17
	r.s = x
	return x
}

func gen(n int) []int {
	r := &rng{s: 0x9E3779B97F4A7C15}
	a := make([]int, n)
	for i := range a {
		a[i] = int(r.next() % 1_000_000_000)
	}
	return a
}

func main() {
	fmt.Println("=== ds18 heap probe ===")

	// ---- 1. 正确性 ----
	small := []int{5, 3, 8, 1, 9, 2, 7}
	hp, _ := h.BuildPush(small)
	hf, _ := h.BuildFloyd(small)
	fmt.Printf("小顶堆性质 push=%v floyd=%v\n", h.CheckMin(hp.Data), h.CheckMin(hf.Data))
	fmt.Printf("大顶堆性质=%v\n", h.CheckMax([]int{9, 7, 8, 3, 5, 2, 1}))
	fmt.Printf("push堆顶=%d floyd堆顶=%d\n", hp.Top(), hf.Top())

	// ---- 2. Top-K 正确性（K=100，N=20 万）----
	N, K := 200_000, 100
	vals := gen(N)
	want := h.SortTopK(vals, K)
	got, cmpSmall := h.TopKSmall(vals, K)
	sort.Ints(got)
	eq := true
	for i := range want {
		if got[i] != want[i] {
			eq = false
			break
		}
	}
	wrong, _ := h.TopKBigWrong(vals, K)
	weq := true
	for i := range want {
		if wrong[i] != want[i] {
			weq = false
			break
		}
	}
	fmt.Printf("TopK小顶堆==全排序前K: %v (K=%d N=%d)\n", eq, K, N)
	fmt.Printf("TopK大顶堆(选反)==正确结果: %v  ← 应为 false\n", weq)
	fmt.Printf("TopK比较次数: 全排序前K=%d(含全排) 小顶堆=%d\n", cmpSortTopK(vals), cmpSmall)
	fmt.Printf("小顶堆结果前5=%v 选反结果前5=%v\n", got[:5], wrong[:5])

	// ---- 3. 建堆：Floyd O(n) vs 逐个 push O(n log n)，n=100 万 ----
	n := 1_000_000
	buildVals := gen(n)
	_, cmpPush := h.BuildPush(buildVals)
	bf, cmpFloyd := h.BuildFloyd(buildVals)
	fmt.Printf("建堆 n=%d: push比较=%d floyd比较=%d 倍数=%.2f\n",
		n, cmpPush, cmpFloyd, float64(cmpPush)/float64(cmpFloyd))
	fmt.Printf("Floyd建堆性质=%v 堆顶=%d\n", h.CheckMin(bf.Data), bf.Top())

	// ---- 4. Top-K 规模实测：N=1000 万 K=100 耗时 ----
	bigN := 10_000_000
	big := gen(bigN)
	t0 := time.Now()
	_, cmpHeapBig := h.TopKSmall(big, K)
	tHeap := time.Since(t0)
	t0 = time.Now()
	_ = h.SortTopK(big, K)
	tSort := time.Since(t0)
	fmt.Printf("TopK N=%d K=%d: 堆耗时=%v 全排序耗时=%v 倍数=%.2f\n",
		bigN, K, tHeap, tSort, float64(tSort)/float64(tHeap))
	cmpSortBig := cmpSortTopK(big)
	fmt.Printf("TopK N=%d 比较次数: 堆=%d 全排序=%d 倍数=%.2f\n",
		bigN, cmpHeapBig, cmpSortBig, float64(cmpSortBig)/float64(cmpHeapBig))

	// ---- 5. 10 亿外推（诚实标注：外推非实测）----
	// 用 N=1000 万实测的每元素耗时线性外推到 10 亿。
	perHeap := float64(tHeap.Nanoseconds()) / float64(bigN)
	perSort := float64(tSort.Nanoseconds()) / float64(bigN)
	extHeap := perHeap * 1e9 / 1e9 // 秒
	extSort := perSort * 1e9 / 1e9
	fmt.Printf("[外推·非实测] 10亿个 K=100: 堆≈%.1fs 全排序≈%.1fs 倍数=%.2f\n",
		extHeap, extSort, extSort/extHeap)
	fmt.Printf("[外推·非实测] 10亿全排序内存≈%.1fGB 堆TopK≈%dB(100个座位)\n",
		float64(1e9)*8/1e9, K*8)

	_ = math.MaxInt
}

func cmpSortTopK(vals []int) int64 {
	// 全排序的比较次数：sort.IntSlice 无法直接拿 Comp，用包装类型统计。
	d := append([]int(nil), vals...)
	c := &countingSlice{data: d}
	sort.Sort(sort.Reverse(c))
	return c.cmp
}

type countingSlice struct {
	data []int
	cmp  int64
}

func (c *countingSlice) Len() int           { return len(c.data) }
func (c *countingSlice) Less(i, j int) bool { c.cmp++; return c.data[i] < c.data[j] }
func (c *countingSlice) Swap(i, j int)      { c.data[i], c.data[j] = c.data[j], c.data[i] }
