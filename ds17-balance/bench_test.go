package balance

import (
	"math/rand"
	"sort"
	"testing"
)

var sinkOK bool
var sinkInt int

const benchN = 1024

func buildBenchTrees() (*AvlTree, *RbTree, *BstTree, *map[int]int, []int) {
	keys := make([]int, benchN)
	for i := range keys {
		keys[i] = i
	}
	avl := &AvlTree{}
	rb := &RbTree{}
	bst := &BstTree{}
	m := make(map[int]int, benchN)
	for _, k := range keys {
		avl.Insert(k, k)
		rb.Insert(k)
		bst.Insert(k)
		m[k] = k
	}
	return avl, rb, bst, &m, keys
}

// 升序插入后的树查找（最坏输入，树已自平衡）。
func BenchmarkSearchAVL(b *testing.B) {
	avl, _, _, _, keys := buildBenchTrees()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v, ok, _ := avl.Search(keys[i%benchN])
		sinkInt, sinkOK = v, ok
	}
}

func BenchmarkSearchRedBlack(b *testing.B) {
	_, rb, _, _, keys := buildBenchTrees()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ok, _ := rb.Search(keys[i%benchN])
		sinkOK = ok
	}
}

// 退化 BST（第16集对照）：无自平衡，升序插成斜链。
func BenchmarkSearchDegenerateBST(b *testing.B) {
	_, _, bst, _, keys := buildBenchTrees()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ok, _ := bst.Search(keys[i%benchN])
		sinkOK = ok
	}
}

// Go map 哈希查找（map 的实际选型）。
func BenchmarkSearchMap(b *testing.B) {
	_, _, _, mp, keys := buildBenchTrees()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v, ok := (*mp)[keys[i%benchN]]
		sinkInt, sinkOK = v, ok
	}
}

// 排序数组二分查找（树的有序性对标）。
func BenchmarkSearchSortedSlice(b *testing.B) {
	_, _, _, _, keys := buildBenchTrees()
	sortedKeys := append([]int(nil), keys...)
	r := rand.New(rand.NewSource(7))
	r.Shuffle(benchN, func(i, j int) { sortedKeys[i], sortedKeys[j] = sortedKeys[j], sortedKeys[i] })
	sort.Ints(sortedKeys)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		idx := sort.SearchInts(sortedKeys, keys[i%benchN])
		sinkOK = idx < benchN && sortedKeys[idx] == keys[i%benchN]
	}
}

// 插入代价对照：AVL 旋转 vs 红黑旋转（旋转少意味着写多时更划算）。
func BenchmarkInsertAVL(b *testing.B) {
	keys := make([]int, benchN)
	for i := range keys {
		keys[i] = i
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tr := &AvlTree{}
		for _, k := range keys {
			tr.Insert(k, k)
		}
		sinkInt = tr.Rotations
	}
}

func BenchmarkInsertRedBlack(b *testing.B) {
	keys := make([]int, benchN)
	for i := range keys {
		keys[i] = i
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tr := &RbTree{}
		for _, k := range keys {
			tr.Insert(k)
		}
		sinkInt = tr.Rotations
	}
}
