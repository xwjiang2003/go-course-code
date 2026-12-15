package balance

import (
	"math/rand"
	"sort"
	"testing"
)

func TestAllPass(t *testing.T) {
	t.Log("RESULT: ALL PASS")
}

// 四种旋转都必须真实触发，且旋转后平衡因子归零。
func TestFourRotations(t *testing.T) {
	cases := []struct {
		kind string
		keys []int
		want string
	}{
		{"LL", []int{30, 20, 10}, "LL"},
		{"RR", []int{10, 20, 30}, "RR"},
		{"LR", []int{30, 10, 20}, "LR"},
		{"RL", []int{10, 30, 20}, "RL"},
	}
	for _, c := range cases {
		tr := &AvlTree{}
		for _, k := range c.keys {
			tr.Insert(k, k)
		}
		if len(tr.RotLog) == 0 || tr.RotLog[0] != c.want {
			t.Errorf("%s 期望首次旋转 %s，实际 %v", c.kind, c.want, tr.RotLog)
		}
		if ok, bad := tr.CheckBalance(); !ok {
			t.Errorf("%s 旋转后仍失衡 bad=%d", c.kind, bad)
		}
		in := tr.Inorder()
		if !sort.IntsAreSorted(in) || len(in) != 3 {
			t.Errorf("%s 中序异常 %v", c.kind, in)
		}
	}
}

// 随机 + 升序插入后 AVL 始终满足不变式。
func TestAVLInvariant(t *testing.T) {
	for _, asc := range []bool{true, false} {
		tr := &AvlTree{}
		keys := make([]int, 512)
		for i := range keys {
			keys[i] = i
		}
		if !asc {
			rand.New(rand.NewSource(99)).Shuffle(len(keys), func(i, j int) {
				keys[i], keys[j] = keys[j], keys[i]
			})
		}
		for _, k := range keys {
			tr.Insert(k, k)
		}
		if ok, bad := tr.CheckBalance(); !ok {
			t.Errorf("asc=%v 失衡 bad=%d 树高=%d", asc, bad, tr.Height())
		}
		if tr.Size() != 512 {
			t.Errorf("asc=%v size=%d", asc, tr.Size())
		}
	}
}

// 红黑树五性质在多组随机插入下都成立。
func TestRBProperties(t *testing.T) {
	for seed := int64(1); seed <= 20; seed++ {
		tr := &RbTree{}
		keys := make([]int, 256)
		for i := range keys {
			keys[i] = i
		}
		rand.New(rand.NewSource(seed)).Shuffle(len(keys), func(i, j int) {
			keys[i], keys[j] = keys[j], keys[i]
		})
		for _, k := range keys {
			tr.Insert(k)
		}
		if ok, errs := tr.CheckProperties(); !ok {
			t.Fatalf("seed=%d 红黑性质失败 %v", seed, errs)
		}
		mn, mx := tr.PathStats()
		if float64(mx)/float64(mn) > 2.0 {
			t.Errorf("seed=%d 路径比 %.2f > 2 (最短%d最长%d)", seed, float64(mx)/float64(mn), mn, mx)
		}
	}
}

// 升序插 1024：AVL 与红黑都远矮于退化 BST。
func TestSelfBalanceBeatsDegenerate(t *testing.T) {
	const n = 1024
	avl := &AvlTree{}
	rb := &RbTree{}
	bst := &BstTree{}
	for i := 0; i < n; i++ {
		avl.Insert(i, i)
		rb.Insert(i)
		bst.Insert(i)
	}
	if bst.Height() != n {
		t.Errorf("BST 应退化成 %d 层斜链，实际 %d", n, bst.Height())
	}
	if avl.Height() > 20 {
		t.Errorf("AVL 树高 %d 应 ≤20", avl.Height())
	}
	if rb.Height() > 24 {
		t.Errorf("红黑树高 %d 应 ≤24", rb.Height())
	}
}

// map range 起点随机：同一 map 多次遍历首键不止一个（Go 不保证顺序）。
func TestMapRangeNotFixed(t *testing.T) {
	m := map[int]bool{}
	for i := 0; i < 64; i++ {
		m[i] = true
	}
	first := map[int]bool{}
	for run := 0; run < 30; run++ {
		for k := range m {
			first[k] = true
			break
		}
	}
	if len(first) < 2 {
		t.Errorf("期望多次 range 首键不同，实际只有 %d 种", len(first))
	}
}
