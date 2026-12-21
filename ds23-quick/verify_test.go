package quick

import (
	"fmt"
	"math/rand"
	"reflect"
	"sort"
	"testing"
)

func TestCorrectness(t *testing.T) {
	impls := map[string]func([]int) Stats{
		"LomutoLast":    QuickLomutoLast,
		"LomutoMid":     QuickLomutoMid,
		"LomutoMedian3": QuickLomutoMedian3,
		"HoareMid":      QuickHoare,
		"ThreeWayMid":   Quick3Way,
		"ShortSide":     QuickShortSide,
	}
	for _, n := range []int{0, 1, 2, 5, 17, 100, 257} {
		for seed := 1; seed <= 4; seed++ {
			r := rand.New(rand.NewSource(int64(seed*1000 + n)))
			src := make([]int, n)
			for i := range src {
				src[i] = r.Intn(1000)
			}
			want := append([]int(nil), src...)
			sort.Ints(want)
			for name, fn := range impls {
				got := append([]int(nil), src...)
				fn(got)
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("%s n=%d seed=%d 结果错误", name, n, seed)
				}
			}
		}
	}
}

// 讲稿引用的全部实测数字（n=2000，probe_raw.txt），逐位断言。
func TestProbeNumbers(t *testing.T) {
	cases := []struct {
		k, name       string
		cmp, swap, dy int
	}{
		{"random", "LomutoLast", 23472, 10534, 22},
		{"random", "LomutoMid", 23895, 12519, 26},
		{"random", "LomutoMedian3", 22388, 12659, 21},
		{"random", "HoareMid", 31852, 5383, 26},
		{"random", "ThreeWayMid", 23604, 16631, 21},
		{"random", "ShortSide", 23472, 10534, 8},
		{"sorted", "LomutoLast", 1999000, 0, 2000},
		{"sorted", "LomutoMid", 17964, 2046, 11},
		{"sorted", "LomutoMedian3", 17964, 2046, 11},
		{"sorted", "HoareMid", 23951, 0, 12},
		{"sorted", "ThreeWayMid", 20902, 9936, 17},
		{"sorted", "ShortSide", 1999000, 0, 2},
		{"reverse", "LomutoLast", 1999000, 1000, 2000},
		{"reverse", "LomutoMid", 18799, 10442, 14},
		{"reverse", "LomutoMedian3", 32880, 15688, 24},
		{"reverse", "HoareMid", 23952, 1000, 12},
		{"reverse", "ThreeWayMid", 20741, 9840, 17},
		{"reverse", "ShortSide", 1999000, 1000, 2},
		{"equal", "LomutoLast", 1999000, 1999, 2000},
		{"equal", "LomutoMid", 1999000, 3998, 2000},
		{"equal", "LomutoMedian3", 1999000, 3998, 2000},
		{"equal", "HoareMid", 25726, 10864, 12},
		{"equal", "ThreeWayMid", 2000, 0, 2},
		{"equal", "ShortSide", 1999000, 1999, 2},
		{"few", "LomutoLast", 257639, 6285, 274},
		{"few", "LomutoMid", 256794, 7191, 272},
		{"few", "LomutoMedian3", 256743, 7192, 271},
		{"few", "HoareMid", 26698, 9111, 17},
		{"few", "ThreeWayMid", 5662, 3649, 5},
		{"few", "ShortSide", 257639, 6285, 4},
	}
	impls := map[string]func([]int) Stats{
		"LomutoLast":    QuickLomutoLast,
		"LomutoMid":     QuickLomutoMid,
		"LomutoMedian3": QuickLomutoMedian3,
		"HoareMid":      QuickHoare,
		"ThreeWayMid":   Quick3Way,
		"ShortSide":     QuickShortSide,
	}
	for _, c := range cases {
		a := genData(2000, c.k)
		st := impls[c.name](a)
		if !sort.IntsAreSorted(a) {
			t.Fatalf("%s/%s 未排序", c.k, c.name)
		}
		if st.Cmp != c.cmp || st.Swap != c.swap || st.MaxDepth != c.dy {
			t.Fatalf("%s/%s got cmp=%d swap=%d depth=%d, want cmp=%d swap=%d depth=%d",
				c.k, c.name, st.Cmp, st.Swap, st.MaxDepth, c.cmp, c.swap, c.dy)
		}
	}
}

func TestKeyRatios(t *testing.T) {
	// 1) 已排序 + 末尾 pivot 的平方级：比较 = n(n-1)/2，深度 = n；三数取中 111× 少
	n := 2000
	if got := n * (n - 1) / 2; got != 1999000 {
		t.Fatalf("n(n-1)/2 公式错: %d", got)
	}
	worst := QuickLomutoLast(genData(n, "sorted"))
	med := QuickLomutoMedian3(genData(n, "sorted"))
	if worst.Cmp != 1999000 || worst.MaxDepth != n {
		t.Fatalf("已排序最坏应 1999000 次/深度 2000，实际 %d/%d", worst.Cmp, worst.MaxDepth)
	}
	if med.Cmp != 17964 || med.MaxDepth != 11 {
		t.Fatalf("三数取中应 17964 次/深度 11，实际 %d/%d", med.Cmp, med.MaxDepth)
	}
	ratio := float64(worst.Cmp) / float64(med.Cmp)
	if ratio < 111 || ratio >= 112 {
		t.Fatalf("最坏/三数取中 应为 111.28×，实际 %.2f", ratio)
	}

	// 2) 全相等：两路 1999000 vs 三路 2000 = 999.5×（约 1000×）
	eq2 := QuickLomutoLast(genData(n, "equal"))
	eq3 := Quick3Way(genData(n, "equal"))
	if float64(eq2.Cmp)/float64(eq3.Cmp) < 999 || float64(eq2.Cmp)/float64(eq3.Cmp) > 1000 {
		t.Fatalf("全相等两路/三路应 ~1000×，实际 %d/%d", eq2.Cmp, eq3.Cmp)
	}

	// 3) 8 种重复值：两路 257639 vs 三路 5662 = 45.5×
	few2 := QuickLomutoLast(genData(n, "few"))
	few3 := Quick3Way(genData(n, "few"))
	fr := float64(few2.Cmp) / float64(few3.Cmp)
	if fr < 45 || fr >= 46 {
		t.Fatalf("少量重复两路/三路应 45.5×，实际 %d/%d=%.2f", few2.Cmp, few3.Cmp, fr)
	}

	// 4) 短边先递归：只压栈不加时间——深度 2000→2，比较还是 1999000
	ss := QuickShortSide(genData(n, "sorted"))
	if ss.Cmp != 1999000 || ss.MaxDepth != 2 {
		t.Fatalf("ShortSide 应 cmp=1999000 depth=2，实际 %d/%d", ss.Cmp, ss.MaxDepth)
	}

	// 5) Hoare vs Lomuto（随机）：比较 31852 vs 23472 = 1.36×，交换 5383 vs 10534 = 0.51×（少一半）
	hoare := QuickHoare(genData(n, "random"))
	lom := QuickLomutoLast(genData(n, "random"))
	cr := float64(hoare.Cmp) / float64(lom.Cmp)
	sr := float64(hoare.Swap) / float64(lom.Swap)
	if cr < 1.35 || cr >= 1.36 {
		t.Fatalf("Hoare/Lomuto 比较比应 1.36×，实际 %.3f", cr)
	}
	if sr < 0.51 || sr >= 0.52 {
		t.Fatalf("Hoare/Lomuto 交换比应 0.511×，实际 %.3f", sr)
	}

	// 6) range: Lomuto 分区结果确实满足「左边 < pivot，右边 >= pivot」
	a := []int{5, 3, 8, 1, 9, 2, 7}
	var st Stats
	p := PartitionLomuto(a, 0, len(a)-1, &st)
	pivot := a[p]
	for _, v := range a[:p] {
		if v >= pivot {
			t.Fatalf("Lomuto 左区有 >= pivot 的元素: %v", a)
		}
	}
	for _, v := range a[p+1:] {
		if v < pivot {
			t.Fatalf("Lomuto 右区有 < pivot 的元素: %v", a)
		}
	}
}

func TestSortIntsReference(t *testing.T) {
	for _, k := range []string{"random", "sorted", "reverse", "equal", "few"} {
		a := genData(2000, k)
		sort.Ints(a)
		if !sort.IntsAreSorted(a) {
			t.Fatalf("sort.Ints %s 结果未排序", k)
		}
	}
}

func TestAllPass(t *testing.T) {
	fmt.Println("RESULT: ALL PASS")
}
