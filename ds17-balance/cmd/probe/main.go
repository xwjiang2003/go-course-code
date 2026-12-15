package main

import (
	"fmt"
	"math/rand"
	"sort"

	"ds17-balance"
)

const N = 1024

func sep(title string) {
	fmt.Println()
	fmt.Println("=== " + title + " ===")
}

// 四种失衡的最小构造，观察旋转前后的平衡因子。
func fourRotations() {
	cases := []struct {
		name string
		keys []int
	}{
		{"LL 右旋", []int{30, 20, 10}},
		{"RR 左旋", []int{10, 20, 30}},
		{"LR 先左后右", []int{30, 10, 20}},
		{"RL 先右后左", []int{10, 30, 20}},
	}
	for _, c := range cases {
		tr := &balance.AvlTree{}
		for _, k := range c.keys {
			tr.Insert(k, k)
		}
		fmt.Printf("%-12s 输入%v 旋转=%d 明细=%v 树高=%d 根=%d\n",
			c.name, c.keys, tr.Rotations, tr.RotDetail, tr.Height(), tr.Root.Key)
	}
}

// 升序插 1024 数：三棵树树高 + 查找比较次数。
func ascendingThreeTrees() {
	keys := make([]int, N)
	for i := range keys {
		keys[i] = i
	}
	avl := &balance.AvlTree{}
	bst := &balance.BstTree{}
	rb := &balance.RbTree{}
	for _, k := range keys {
		avl.Insert(k, k)
		bst.Insert(k)
		rb.Insert(k)
	}

	var avlCmp, bstCmp, rbCmp int
	for _, k := range keys {
		_, _, c := avl.Search(k)
		avlCmp += c
		_, c = bst.Search(k)
		bstCmp += c
		_, c = rb.Search(k)
		rbCmp += c
	}
	avlAvg := float64(avlCmp) / N
	bstAvg := float64(bstCmp) / N
	rbAvg := float64(rbCmp) / N

	fmt.Printf("节点数: %d\n", N)
	fmt.Printf("AVL  树高: %d  平均比较: %.2f  旋转次数: %d\n", avl.Height(), avlAvg, avl.Rotations)
	fmt.Printf("红黑 树高: %d  平均比较: %.2f  旋转次数: %d  变色次数: %d\n", rb.Height(), rbAvg, rb.Rotations, rb.Recolors)
	fmt.Printf("BST  树高: %d  平均比较: %.2f  （无自平衡）\n", bst.Height(), bstAvg)

	okRB, errsRB := rb.CheckProperties()
	okAVL, badAVL := avl.CheckBalance()
	fmt.Printf("红黑性质校验: %v %v\n", okRB, errsRB)
	fmt.Printf("AVL 不变式校验: %v (bad=%d)\n", okAVL, badAVL)
	mn, mx := rb.PathStats()
	fmt.Printf("红黑路径: 最短=%d 最长=%d 比值=%.2f\n", mn, mx, float64(mx)/float64(mn))
}

// 红黑树最长/最短路径比：多组随机顺序插入，找最大比值。
func rbPathRatios() {
	keys := make([]int, N)
	for i := range keys {
		keys[i] = i
	}
	worst := 0.0
	var worstSeed int64
	var worstMin, worstMax int
	counts := map[string]int{}
	for seed := int64(1); seed <= 40; seed++ {
		rb := &balance.RbTree{}
		shuffled := append([]int(nil), keys...)
		rand.New(rand.NewSource(seed)).Shuffle(N, func(i, j int) {
			shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
		})
		for _, k := range shuffled {
			rb.Insert(k)
		}
		mn, mx := rb.PathStats()
		ratio := float64(mx) / float64(mn)
		counts[fmt.Sprintf("%.2f", ratio)]++
		if ratio > worst {
			worst = ratio
			worstSeed = seed
			worstMin, worstMax = mn, mx
		}
		if ok, errs := rb.CheckProperties(); !ok {
			fmt.Printf("seed=%d 红黑性质失败: %v\n", seed, errs)
		}
	}
	fmt.Printf("种子数: 40  节点数: %d\n", N)
	fmt.Printf("最坏路径比: %.2f (seed=%d, 最短=%d 最长=%d)\n", worst, worstSeed, worstMin, worstMax)
	dist := sortedCounts(counts)
	if len(dist) > 6 {
		dist = dist[:6]
	}
	fmt.Printf("比值分布(前6): %v\n", dist)

	// 升序插入的路径比（对撞：仍守 ≤2）
	rb := &balance.RbTree{}
	for _, k := range keys {
		rb.Insert(k)
	}
	mn, mx := rb.PathStats()
	fmt.Printf("升序插入路径比: 最短=%d 最长=%d 比值=%.2f\n", mn, mx, float64(mx)/float64(mn))
}

func sortedCounts(m map[string]int) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	out := make([]string, 0, len(ks))
	for _, k := range ks {
		out = append(out, fmt.Sprintf("%s:×%d", k, m[k]))
	}
	return out
}

// Go map 每次 range 顺序不同：同一批键 range 三次看前几个键。
func mapRangeOrder() {
	m := map[int]bool{}
	keys := []int{3, 1, 4, 1, 5, 9, 2, 6, 5, 3, 5, 8, 9, 7, 9, 3}
	for _, k := range keys {
		m[k] = true
	}
	fmt.Printf("插入键: %v（去重后 %d 个）\n", keys, len(m))
	for i := 1; i <= 3; i++ {
		got := []int{}
		for k := range m {
			got = append(got, k)
		}
		fmt.Printf("range 第%d次 前8键: %v\n", i, got[:8])
	}
	fmt.Println("说明: Go map 不保证遍历顺序，每次 range 起点随机（此处仅为一次运行的样例）")
}

func main() {
	sep("1) AVL 四种旋转：平衡因子变化")
	fourRotations()

	sep("2) 升序插 1024 数：AVL / 红黑 / BST 三树对照")
	ascendingThreeTrees()

	sep("3) 红黑树路径比（40 组随机顺序）")
	rbPathRatios()

	sep("4) Go map range 顺序实测")
	mapRangeOrder()
}
