// probe 构造两组同样的数据（0..n-1），一组随机顺序插入、一组升序插入，
// 实测树高与查找比较次数，验证「有序输入让 BST 退化成链表」。
package main

import (
	"fmt"
	"math/rand"

	"ds16-bst"
)

func main() {
	const n = 1024

	keys := make([]int, n)
	for i := range keys {
		keys[i] = i
	}

	// 随机顺序：固定种子保证可复现
	r := rand.New(rand.NewSource(20261212))
	shuffled := append([]int(nil), keys...)
	r.Shuffle(n, func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })

	randTree := bst.Build(shuffled, 0)
	sortedTree := bst.Build(keys, 0)

	randH := bst.Height(randTree.Root)
	sortedH := bst.Height(sortedTree.Root)

	randAvg, randMax := bst.SearchAll(randTree, keys)
	sortedAvg, sortedMax := bst.SearchAll(sortedTree, keys)

	fmt.Println("=== 同一批 1024 个数：随机顺序插入 vs 升序插入 ===")
	fmt.Printf("节点数:                 %d\n", n)
	fmt.Printf("随机插入 树高:          %d\n", randH)
	fmt.Printf("升序插入 树高:          %d\n", sortedH)
	fmt.Printf("随机插入 查找平均比较:  %.2f\n", randAvg)
	fmt.Printf("随机插入 查找最多比较:  %d\n", randMax)
	fmt.Printf("升序插入 查找平均比较: %.2f\n", sortedAvg)
	fmt.Printf("升序插入 查找最多比较: %d\n", sortedMax)

	// 递增插入时每一步树高：验证「一路向右下长成斜链」
	grow := bst.Tree[int, int]{}
	fmt.Println("--- 升序插入过程树高抽样（插入第 k 个数后的树高）---")
	for _, k := range []int{1, 2, 4, 8, 16, 32, 64, 128, 256, 512, 1024} {
		for i := 0; i < k; i++ {
			if i >= grow.Size() {
				grow.Insert(i, i)
			}
		}
		if grow.Size() >= k {
			fmt.Printf("n=%4d  height=%d\n", k, bst.Height(grow.Root))
		}
	}
}
