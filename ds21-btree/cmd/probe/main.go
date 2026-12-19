// 第21集 probe：树高、磁盘 IO 次数、扇出常数、范围查询节点访问数。
// 输出写入 probe_raw.txt，讲稿数字逐位对照本文件。
package main

import (
	"fmt"

	bpt "ds21-btree"
)

const N = 1_000_000

func main() {
	fmt.Println("=== 扇出常数（4KB 页）===")
	fmt.Printf("PAGE_BYTES=4096\nENTRY_BYTES=16\nFANOUT=%d\n", 4096/16)

	fmt.Println("=== 树高对照（同 100 万条数据）===")
	fmt.Printf("N=%d\n", N)
	fmt.Printf("BST_HEIGHT=%d\n", bpt.BSTHeight(N))
	fmt.Printf("BPLUS_HEIGHT_THEORY=%d\n", bpt.BPlusHeight(N, bpt.Order))

	tree := bpt.New()
	for i := 0; i < N; i++ {
		tree.Insert(i, i*2)
	}
	fmt.Printf("BPLUS_HEIGHT_ACTUAL=%d\n", tree.Height())
	fmt.Printf("BPLUS_NODES=%d\n", tree.CountNodes())
	fmt.Printf("BPLUS_LEAVES=%d\n", tree.CountLeaves())
	fmt.Printf("BPLUS_SIZE=%d\n", tree.Size())
	fmt.Printf("LEAF_CHAIN_OK=%v\n", tree.CheckLeafChain())

	fmt.Println("=== 单点查找磁盘 IO（访问节点数）===")
	key := 777777
	v, ok, io := tree.Search(key)
	fmt.Printf("BPLUS_SEARCH_IO=%d KEY=%d FOUND=%v VALUE=%d\n", io, key, ok, v)
	fmt.Printf("BST_SEARCH_IO=%d\n", bpt.BSTHeight(N))
	fmt.Printf("SEARCH_IO_RATIO=%.2f\n", float64(bpt.BSTHeight(N))/float64(io))

	fmt.Println("=== 范围查询 [500000,500100)节点访问数 ===")
	lo, hi := 500000, 500100
	got, rio := tree.Range(lo, hi, 0)
	fmt.Printf("BPLUS_RANGE_IO=%d FOUND=%d\n", rio, len(got))
	fmt.Printf("BSTRangeIO=%d\n", bpt.BSTRangeIO(N, len(got)))
	fmt.Printf("RANGE_IO_RATIO=%.2f\n", float64(bpt.BSTRangeIO(N, len(got)))/float64(rio))
	fmt.Printf("RANGE_FIRST=%d RANGE_LAST=%d\n", got[0], got[len(got)-1])
}
