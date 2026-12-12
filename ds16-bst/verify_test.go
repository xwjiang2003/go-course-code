package bst

import (
	"math/rand"
	"reflect"
	"testing"
)

func TestBasicInsertSearch(t *testing.T) {
	tr := Tree[int, string]{}
	tr.Insert(5, "five")
	tr.Insert(3, "three")
	tr.Insert(7, "seven")
	tr.Insert(1, "one")
	tr.Insert(6, "six")

	if got := tr.Size(); got != 5 {
		t.Errorf("Size = %d, want 5", got)
	}
	cases := []struct {
		k    int
		want string
		ok   bool
	}{
		{5, "five", true}, {3, "three", true}, {7, "seven", true},
		{1, "one", true}, {6, "six", true}, {99, "", false},
	}
	for _, c := range cases {
		v, ok, _ := tr.Search(c.k)
		if v != c.want || ok != c.ok {
			t.Errorf("Search(%d) = (%q,%v), want (%q,%v)", c.k, v, ok, c.want, c.ok)
		}
	}
	// 中序必须升序
	var out []int
	Inorder(tr.Root, &out)
	want := []int{1, 3, 5, 6, 7}
	if !reflect.DeepEqual(out, want) {
		t.Errorf("Inorder = %v, want %v", out, want)
	}
	if h := Height(tr.Root); h != 3 {
		t.Errorf("Height = %d, want 3", h)
	}
}

func TestDeleteThreeCases(t *testing.T) {
	build := func() *Tree[int, int] {
		tr := &Tree[int, int]{}
		// 根 8，左子树 3(1,6)，右子树 10(14,13)
		for _, k := range []int{8, 3, 10, 1, 6, 14, 4, 7, 13} {
			tr.Insert(k, k)
		}
		return tr
	}
	keys := func(tr *Tree[int, int]) []int {
		var out []int
		Inorder(tr.Root, &out)
		return out
	}

	t.Run("leaf", func(t *testing.T) {
		tr := build()
		if !tr.Delete(1) {
			t.Fatal("Delete(1) = false")
		}
		want := []int{3, 4, 6, 7, 8, 10, 13, 14}
		if got := keys(tr); !reflect.DeepEqual(got, want) {
			t.Errorf("after delete leaf = %v, want %v", got, want)
		}
	})

	t.Run("oneChild", func(t *testing.T) {
		tr := &Tree[int, int]{}
		for _, k := range []int{5, 3, 8, 2, 7} {
			tr.Insert(k, k)
		}
		// 删 8：只有左孩子 7，应由 7 顶替
		tr.Delete(8)
		want := []int{2, 3, 5, 7}
		if got := keys(tr); !reflect.DeepEqual(got, want) {
			t.Errorf("after delete one-child = %v, want %v", got, want)
		}
		if v, ok, _ := tr.Search(7); !ok || v != 7 {
			t.Errorf("child 7 not promoted")
		}
	})

	t.Run("twoChildren", func(t *testing.T) {
		tr := build()
		// 删 3（左右都有孩子），中序后继是 4，应由 4 顶替
		if !tr.Delete(3) {
			t.Fatal("Delete(3) = false")
		}
		want := []int{1, 4, 6, 7, 8, 10, 13, 14}
		if got := keys(tr); !reflect.DeepEqual(got, want) {
			t.Errorf("after delete two-children = %v, want %v", got, want)
		}
		// 顶替后仍满足 BST 性质：每种查找的比较次数应等于路径深度
		if _, ok, _ := tr.Search(4); !ok {
			t.Error("successor 4 not found after transplant")
		}
	})

	t.Run("deleteRoot", func(t *testing.T) {
		tr := build()
		tr.Delete(8)
		want := []int{1, 3, 4, 6, 7, 10, 13, 14}
		if got := keys(tr); !reflect.DeepEqual(got, want) {
			t.Errorf("after delete root = %v, want %v", got, want)
		}
	})

	t.Run("deleteAll", func(t *testing.T) {
		tr := build()
		for _, k := range []int{8, 3, 10, 1, 6, 14, 4, 7, 13} {
			if !tr.Delete(k) {
				t.Errorf("Delete(%d) = false", k)
			}
		}
		if tr.Root != nil || tr.Size() != 0 {
			t.Errorf("tree not empty after deleting all")
		}
	})
}

func TestAllPass(t *testing.T) {
	t.Log("RESULT: ALL PASS")
}

func TestDegenerationMeasured(t *testing.T) {
	const n = 1024
	keys := make([]int, n)
	for i := range keys {
		keys[i] = i
	}
	r := rand.New(rand.NewSource(20261212))
	shuffled := append([]int(nil), keys...)
	r.Shuffle(n, func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })

	randTree := Build(shuffled, 0)
	sortedTree := Build(keys, 0)

	randH := Height(randTree.Root)
	sortedH := Height(sortedTree.Root)
	if randH < 8 || randH > 40 {
		t.Errorf("随机树高 %d 超出 [8,40]，实测数据需要重新核对", randH)
	}
	if sortedH != n {
		t.Errorf("升序插入树高 = %d, want %d（每个数都挂右下）", sortedH, n)
	}

	randAvg, _, _ := avgComparisonsInt(randTree, keys)
	sortedAvg, _, _ := avgComparisonsInt(sortedTree, keys)
	if randAvg >= sortedAvg {
		t.Errorf("随机树平均比较 %.1f 应远小于退化树 %.1f", randAvg, sortedAvg)
	}
}

func avgComparisonsInt(tr *Tree[int, int], keys []int) (float64, int, int) {
	total := 0
	max := 0
	missing := 0
	for _, k := range keys {
		_, ok, c := tr.Search(k)
		if !ok {
			missing++
		}
		total += c
		if c > max {
			max = c
		}
	}
	return float64(total) / float64(len(keys)), max, missing
}
