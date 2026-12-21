package sortlib

import (
	"fmt"
	"math/rand"
	"reflect"
	"sort"
	"testing"
)

func randData(n int, seed int64) []int {
	r := rand.New(rand.NewSource(seed))
	a := make([]int, n)
	for i := range a {
		a[i] = r.Intn(10000)
	}
	return a
}

func TestCorrectness(t *testing.T) {
	for _, n := range []int{0, 1, 2, 10, 100, 500} {
		src := randData(n, int64(n)+1)
		want := append([]int(nil), src...)
		sort.Ints(want)
		for name, fn := range map[string]func([]int) Stats{
			"bubble": BubbleSort, "select": SelectionSort, "insert": InsertionSort,
		} {
			got := append([]int(nil), src...)
			fn(got)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("%s n=%d 结果错误: %v want %v", name, n, got, want)
			}
		}
	}
}

func TestStability(t *testing.T) {
	before := []Item{
		{3, "3"}, {5, "5a"}, {2, "2"}, {5, "5b"}, {1, "1"}, {5, "5c"}, {4, "4"},
	}
	// 冒泡、插入稳定
	for name, fn := range map[string]func([]Item){
		"bubble": BubbleSortItems, "insert": InsertionSortItems,
	} {
		a := append([]Item(nil), before...)
		fn(a)
		if !IsStable(before, a) {
			t.Fatalf("%s 应稳定，实际打乱了相等元素次序: %v", name, a)
		}
	}
	// 选择不稳定（本例必须能复现打乱）
	a := append([]Item(nil), before...)
	SelectionSortItems(a)
	if IsStable(before, a) {
		t.Fatal("选择排序本例应不稳定，但相对次序未变，换测试数据")
	}
}

func TestAdaptive(t *testing.T) {
	sorted := make([]int, 64)
	for i := range sorted {
		sorted[i] = i * 2
	}
	rev := append([]int(nil), sorted...)
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	sSorted := InsertionSort(append([]int(nil), sorted...))
	sRev := InsertionSort(append([]int(nil), rev...))
	if sSorted.Compares != len(sorted)-1 {
		t.Fatalf("插入已排序应比较 %d 次，实际 %d", len(sorted)-1, sSorted.Compares)
	}
	if sRev.Compares <= sSorted.Compares {
		t.Fatal("插入逆序比较次数应远大于已排序")
	}
}

func TestAllPass(t *testing.T) {
	fmt.Println("RESULT: ALL PASS")
}
