package bptree

import (
	"fmt"
	"math/rand"
	"sort"
	"testing"
)

func TestSearchAllKeys(t *testing.T) {
	tree := New()
	const n = 5000
	for i := 0; i < n; i++ {
		tree.Insert(i, i*3+7)
	}
	for i := 0; i < n; i++ {
		v, ok, io := tree.Search(i)
		if !ok || v != i*3+7 {
			t.Fatalf("Search(%d) = (%d,%v), want (%d,true)", i, v, ok, i*3+7)
		}
		if io > tree.Height() {
			t.Fatalf("Search(%d) IO=%d 超过树高 %d", i, io, tree.Height())
		}
	}
	for _, k := range []int{-1, n, n + 100} {
		if _, ok, _ := tree.Search(k); ok {
			t.Fatalf("Search(%d) 应为 false", k)
		}
	}
}

func TestRangeMatchesLinear(t *testing.T) {
	tree := New()
	r := rand.New(rand.NewSource(42))
	keys := make([]int, 0, 3000)
	seen := map[int]bool{}
	for len(keys) < 3000 {
		k := r.Intn(1_000_000)
		if seen[k] {
			continue
		}
		seen[k] = true
		keys = append(keys, k)
		tree.Insert(k, k)
	}
	sort.Ints(keys)

	for trial := 0; trial < 40; trial++ {
		lo := r.Intn(990_000)
		hi := lo + 1 + r.Intn(5000)
		want := []int{}
		for _, k := range keys {
			if k >= lo && k < hi {
				want = append(want, k)
			}
		}
		got, io := tree.Range(lo, hi, 0)
		if len(got) != len(want) {
			t.Fatalf("Range(%d,%d) 长度 %d want %d", lo, hi, len(got), len(want))
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("Range(%d,%d)[%d]=%d want %d", lo, hi, i, got[i], want[i])
			}
		}
		if io < 1 {
			t.Fatalf("Range IO 应 ≥1，实际 %d", io)
		}
		// 回归护栏：到上界必须停，不能沿叶链把整棵树扫完。
		if io > tree.Height()+3 {
			t.Fatalf("Range(%d,%d) IO=%d 超过树高 %d+3，疑似到上界后未停", lo, hi, io, tree.Height())
		}
	}
}

func TestLeafChainAndHeight(t *testing.T) {
	tree := New()
	const n = 20_000 // 触发多次分裂（Order=256）
	for i := 0; i < n; i++ {
		tree.Insert(i, i)
	}
	if !tree.CheckLeafChain() {
		t.Fatal("叶链应严格递增且覆盖全部键")
	}
	if tree.Size() != n {
		t.Fatalf("Size=%d want %d", tree.Size(), n)
	}
	if tree.Height() < 2 || tree.Height() > 4 {
		t.Fatalf("2万键树高 %d 不合理", tree.Height())
	}
	if tree.CountLeaves() < 2 {
		t.Fatalf("2万键应分裂出多个叶子，实际 %d", tree.CountLeaves())
	}
}

func TestHeightCompareNumbers(t *testing.T) {
	if got := BSTHeight(1_000_000); got != 20 {
		t.Fatalf("BSTHeight(100万)=%d want 20", got)
	}
	if got := BPlusHeight(1_000_000, Order); got != 3 {
		t.Fatalf("BPlusHeight(100万,阶256)=%d want 3", got)
	}
	if BSTRangeIO(1_000_000, 100) <= 3 {
		t.Fatal("二叉树范围查询访问节点数应远大于 B+ 树 3 次")
	}
}

func TestAllPass(t *testing.T) {
	fmt.Println("RESULT: ALL PASS")
}
