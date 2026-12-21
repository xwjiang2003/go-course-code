// probe 输出本集讲稿要用的实测数字（比较次数/交换次数/稳定性/最好最坏）。
package main

import (
	"fmt"
	"math/rand"

	sl "ds22-sort"
)

const n = 64

func randomArr(seed int64) []int {
	r := rand.New(rand.NewSource(seed))
	a := make([]int, n)
	for i := range a {
		a[i] = r.Intn(1000)
	}
	return a
}

func sortedArr() []int {
	a := make([]int, n)
	for i := range a {
		a[i] = i * 2
	}
	return a
}

func reversedArr() []int {
	a := sortedArr()
	for i, j := 0, len(a)-1; i < j; i, j = i+1, j-1 {
		a[i], a[j] = a[j], a[i]
	}
	return a
}

func copyArr(a []int) []int {
	b := make([]int, len(a))
	copy(b, a)
	return b
}

func main() {
	fmt.Println("=== ds22 probe: 三种平方级排序实测 ===")
	fmt.Printf("样本 n=%d\n\n", n)

	// 1) 随机数据：比较次数 / 写入次数
	base := randomArr(42)
	fmt.Println("[随机数据 seed=42]")
	for name, fn := range map[string]func([]int) sl.Stats{
		"冒泡": sl.BubbleSort,
		"选择": sl.SelectionSort,
		"插入": sl.InsertionSort,
	} {
		s := fn(copyArr(base))
		fmt.Printf("%s: 比较 %d, 写入 %d\n", name, s.Compares, s.Writes)
	}
	fmt.Printf("理论 n(n-1)/2 = %d\n\n", n*(n-1)/2)

	// 2) 最好/最坏：插入排序自适应
	fmt.Println("[最好/最坏：插入排序]")
	sSorted := sl.InsertionSort(copyArr(sortedArr()))
	sRev := sl.InsertionSort(copyArr(reversedArr()))
	fmt.Printf("插入·已排序: 比较 %d, 写入 %d\n", sSorted.Compares, sSorted.Writes)
	fmt.Printf("插入·逆序:   比较 %d, 写入 %d\n", sRev.Compares, sRev.Writes)
	fmt.Printf("插入已排序/逆序 比较次数比: 1 : %d\n\n", sRev.Compares/sSorted.Compares)

	// 3) 选择排序：无论输入是否有序，比较恒定
	fmt.Println("[选择排序：不看数据]")
	selSorted := sl.SelectionSort(copyArr(sortedArr()))
	selRev := sl.SelectionSort(copyArr(reversedArr()))
	fmt.Printf("选择·已排序: 比较 %d\n选择·逆序:   比较 %d\n\n", selSorted.Compares, selRev.Compares)

	// 4) 冒泡早停
	fmt.Println("[冒泡早停]")
	bubSorted := sl.BubbleSort(copyArr(sortedArr()))
	bubRev := sl.BubbleSort(copyArr(reversedArr()))
	fmt.Printf("冒泡·已排序: 比较 %d\n冒泡·逆序:   比较 %d\n\n", bubSorted.Compares, bubRev.Compares)

	// 5) 稳定性：带标签相等键
	fmt.Println("[稳定性：相等键 5a/5b/5c 相对次序]")
	before := []sl.Item{
		{Key: 3, Label: "3"}, {Key: 5, Label: "5a"}, {Key: 2, Label: "2"},
		{Key: 5, Label: "5b"}, {Key: 1, Label: "1"}, {Key: 5, Label: "5c"}, {Key: 4, Label: "4"},
	}
	show := func(name string, sortFn func([]sl.Item)) {
		a := make([]sl.Item, len(before))
		copy(a, before)
		sortFn(a)
		labels := ""
		for i, it := range a {
			if i > 0 {
				labels += " "
			}
			labels += it.Label
		}
		fmt.Printf("%s: %s → 稳定=%v\n", name, labels, sl.IsStable(before, a))
	}
	show("冒泡", sl.BubbleSortItems)
	show("选择", sl.SelectionSortItems)
	show("插入", sl.InsertionSortItems)
}
