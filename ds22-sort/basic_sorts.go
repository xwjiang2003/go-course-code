// Package main 实现三种平方级排序：冒泡、选择、插入。
// 每个函数带计数器，用于讲清「比较次数 / 交换次数 / 稳定性 / 最好最坏」。
package sortlib

// Stats 记录一次排序的比较次数与交换（写入）次数。
type Stats struct {
	Compares int // 键值比较次数
	Writes   int // 数组写入次数（交换算 2 次写，插入后移算 1 次写）
}

// Item 带标签的元素：Key 用于排序，Label 用于观察稳定性。
type Item struct {
	Key   int
	Label string
}

// BubbleSort 冒泡：相邻比较，逆序就交换；一轮把最大值冒到末尾。
// 稳定：相等时不交换（cmp > 0 才换）。自适应：已排序时一趟早停。
func BubbleSort(a []int) Stats {
	var s Stats
	n := len(a)
	for i := 0; i < n-1; i++ {
		swapped := false
		for j := 0; j < n-1-i; j++ {
			s.Compares++
			if a[j] > a[j+1] {
				a[j], a[j+1] = a[j+1], a[j]
				s.Writes += 2
				swapped = true
			}
		}
		if !swapped {
			break // 已排序，提前结束——这是「自适应」
		}
	}
	return s
}

// SelectionSort 选择：每轮在未排序区找最小，换到当前位置。
// 不稳定：把最小换到前面时会跨过相等元素，打乱其相对次序。
// 非自适应：无论输入是否有序，比较次数恒为 n(n-1)/2。
func SelectionSort(a []int) Stats {
	var s Stats
	n := len(a)
	for i := 0; i < n-1; i++ {
		min := i
		for j := i + 1; j < n; j++ {
			s.Compares++
			if a[j] < a[min] {
				min = j
			}
		}
		if min != i {
			a[i], a[min] = a[min], a[i]
			s.Writes += 2
		}
	}
	return s
}

// InsertionSort 插入：前 i 个已有序，把 a[i] 往后挪到正确位置。
// 稳定：只有严格大于（> key）才后移，相等元素留在前面。
// 自适应：已排序时每个元素只比一次就不动，总比较 n-1。
func InsertionSort(a []int) Stats {
	var s Stats
	n := len(a)
	for i := 1; i < n; i++ {
		key := a[i]
		j := i - 1
		for j >= 0 {
			s.Compares++
			if a[j] > key {
				a[j+1] = a[j] // 后移一格
				s.Writes++
				j--
			} else {
				break
			}
		}
		a[j+1] = key // 插入到正确位置
		s.Writes++
	}
	return s
}

// ---------- 带标签版本：只用于观察稳定性，逻辑与上面完全一致 ----------

// BubbleSortItems 冒泡（带标签），稳定。
func BubbleSortItems(a []Item) {
	n := len(a)
	for i := 0; i < n-1; i++ {
		swapped := false
		for j := 0; j < n-1-i; j++ {
			if a[j].Key > a[j+1].Key {
				a[j], a[j+1] = a[j+1], a[j]
				swapped = true
			}
		}
		if !swapped {
			break
		}
	}
}

// SelectionSortItems 选择（带标签），不稳定。
func SelectionSortItems(a []Item) {
	n := len(a)
	for i := 0; i < n-1; i++ {
		min := i
		for j := i + 1; j < n; j++ {
			if a[j].Key < a[min].Key {
				min = j
			}
		}
		if min != i {
			a[i], a[min] = a[min], a[i]
		}
	}
}

// InsertionSortItems 插入（带标签），稳定。
func InsertionSortItems(a []Item) {
	n := len(a)
	for i := 1; i < n; i++ {
		key := a[i]
		j := i - 1
		for j >= 0 && a[j].Key > key.Key {
			a[j+1] = a[j]
			j--
		}
		a[j+1] = key
	}
}

// IsStable 检查排序后相同 Key 的元素是否保持原始相对次序（按 Label 出现顺序）。
// order 是排序前的 Label 顺序；对每个 Key，比较排序后该 Key 的 Label 子序列是否与 order 一致。
func IsStable(before, after []Item) bool {
	// 每个 key 的标签出现次序（排序前）
	seq := map[int][]string{}
	for _, it := range before {
		seq[it.Key] = append(seq[it.Key], it.Label)
	}
	// 按 key 分组收集排序后的标签次序
	got := map[int][]string{}
	for _, it := range after {
		got[it.Key] = append(got[it.Key], it.Label)
	}
	for k, want := range seq {
		g := got[k]
		if len(g) != len(want) {
			return false
		}
		for i := range want {
			if want[i] != g[i] {
				return false
			}
		}
	}
	return true
}
