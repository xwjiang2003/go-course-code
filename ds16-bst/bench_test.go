package bst

import (
	"math/rand"
	"testing"
)

var sinkFound bool
var sinkVal int

func buildBenchTrees(n int) (*Tree[int, int], *Tree[int, int], []int) {
	keys := make([]int, n)
	for i := range keys {
		keys[i] = i
	}
	r := rand.New(rand.NewSource(20261212))
	shuffled := append([]int(nil), keys...)
	r.Shuffle(n, func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
	return Build(shuffled, 7), Build(keys, 7), keys
}

// 随机树查找（近似平衡，树高约 2*log n）。
func BenchmarkSearchRandomTree(b *testing.B) {
	tree, _, keys := buildBenchTrees(1024)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v, ok, _ := tree.Search(keys[i%len(keys)])
		sinkVal, sinkFound = v, ok
	}
}

// 退化成链表的树查找（升序插入，树高 = n）。
func BenchmarkSearchDegenerateTree(b *testing.B) {
	_, tree, keys := buildBenchTrees(1024)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v, ok, _ := tree.Search(keys[i%len(keys)])
		sinkVal, sinkFound = v, ok
	}
}

// 顺序查找对照：同样数据用 slice 从头找。
func BenchmarkSearchSliceLinear(b *testing.B) {
	_, _, keys := buildBenchTrees(1024)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		target := keys[i%len(keys)]
		found := false
		for _, k := range keys {
			if k == target {
				found = true
				break
			}
		}
		sinkFound = found
	}
}
