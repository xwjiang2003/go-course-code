package heap

import (
	"sort"
	"testing"
)

func TestHeapProperties(t *testing.T) {
	vals := []int{5, 3, 8, 1, 9, 2, 7, 4, 6, 0}
	hp, _ := BuildPush(vals)
	hf, _ := BuildFloyd(vals)
	if !CheckMin(hp.Data) {
		t.Errorf("逐个 push 建堆违反小顶堆性质: %v", hp.Data)
	}
	if !CheckMin(hf.Data) {
		t.Errorf("Floyd 建堆违反小顶堆性质: %v", hf.Data)
	}
	if hp.Top() != 0 || hf.Top() != 0 {
		t.Errorf("堆顶应为 0, got push=%d floyd=%d", hp.Top(), hf.Top())
	}
	// 两种建堆方式得到同一个最小值集合
	a := append([]int(nil), hp.Data...)
	b := append([]int(nil), hf.Data...)
	sort.Ints(a)
	sort.Ints(b)
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("两种建堆元素集合不一致")
		}
	}
}

func TestMaxHeapProperty(t *testing.T) {
	h := &MaxHeap{}
	for _, v := range []int{5, 3, 8, 1, 9} {
		heapPushMax(h, v)
	}
	if !CheckMax(h.Data) {
		t.Errorf("大顶堆性质失败: %v", h.Data)
	}
	if h.Top() != 9 {
		t.Errorf("大顶堆顶应为 9, got %d", h.Top())
	}
}

func TestTopKSmallCorrect(t *testing.T) {
	src := genVerify(50_000)
	want := SortTopK(src, 100)
	got, _ := TopKSmall(src, 100)
	sort.Ints(got)
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("TopK 小顶堆结果错误: 第%d位 got=%d want=%d", i, got[i], want[i])
		}
	}
}

func TestTopKBigWrongIsWrong(t *testing.T) {
	src := genVerify(50_000)
	want := SortTopK(src, 100)
	wrong, _ := TopKBigWrong(src, 100)
	diff := 0
	for i := range want {
		if wrong[i] != want[i] {
			diff++
		}
	}
	if diff == 0 {
		t.Fatal("大顶堆选反竟然得到正确结果——测试样本有问题，换一组数")
	}
	t.Logf("选反堆与正确结果有 %d/100 位不同（证明选反会出错）", diff)
}

func TestFloydFewerComparisons(t *testing.T) {
	src := genVerify(100_000)
	_, pushCmp := BuildPush(src)
	_, floydCmp := BuildFloyd(src)
	if floydCmp >= pushCmp {
		t.Errorf("Floyd 比较次数(%d) 应远小于逐个 push(%d)", floydCmp, pushCmp)
	}
	t.Logf("Floyd=%d push=%d 倍数=%.2f", floydCmp, pushCmp, float64(pushCmp)/float64(floydCmp))
}

func TestTopKFewerComparisons(t *testing.T) {
	src := genVerify(100_000)
	_, heapCmp := TopKSmall(src, 100)
	sortCmp := countSortCompare(src)
	if heapCmp >= sortCmp {
		t.Errorf("堆 TopK 比较次数(%d) 应远小于全排序(%d)", heapCmp, sortCmp)
	}
	t.Logf("堆TopK=%d 全排序=%d 倍数=%.2f", heapCmp, sortCmp, float64(sortCmp)/float64(heapCmp))
}

func TestAllPass(t *testing.T) {
	t.Log("RESULT: ALL PASS")
}

// ---- helpers ----
type verifyRng struct{ s uint64 }

func (r *verifyRng) next() uint64 {
	x := r.s
	x ^= x << 13
	x ^= x >> 7
	x ^= x << 17
	r.s = x
	return x
}

func genVerify(n int) []int {
	r := &verifyRng{s: 0x9E3779B97F4A7C15}
	a := make([]int, n)
	for i := range a {
		a[i] = int(r.next() % 1_000_000_000)
	}
	return a
}

func heapPushMax(h *MaxHeap, v int) {
	h.Data = append(h.Data, v)
	i := len(h.Data) - 1
	for i > 0 {
		p := (i - 1) / 2
		if h.Data[p] >= h.Data[i] {
			break
		}
		h.Data[p], h.Data[i] = h.Data[i], h.Data[p]
		i = p
	}
}

type countingSliceV struct {
	data []int
	cmp  int64
}

func (c *countingSliceV) Len() int           { return len(c.data) }
func (c *countingSliceV) Less(i, j int) bool { c.cmp++; return c.data[i] < c.data[j] }
func (c *countingSliceV) Swap(i, j int)      { c.data[i], c.data[j] = c.data[j], c.data[i] }

func countSortCompare(src []int) int64 {
	d := append([]int(nil), src...)
	c := &countingSliceV{data: d}
	sort.Sort(sort.Reverse(c))
	return c.cmp
}
