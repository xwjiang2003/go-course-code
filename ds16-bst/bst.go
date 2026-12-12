// Package bst 是一棵泛型二叉搜索树（BST），用于 ds16 课程实测。
// 键类型 K 需满足 cmp.Ordered；值类型 V 任意。所有查找/插入/删除都沿
// 「左小右大」的不变式走，比较次数可被观测，便于对比树形对代价的影响。
package bst

import "cmp"

// Node 是树的一个节点。
type Node[K cmp.Ordered, V any] struct {
	Key   K
	Val   V
	Left  *Node[K, V]
	Right *Node[K, V]
}

// Tree 持有一个根节点与节点计数。
type Tree[K cmp.Ordered, V any] struct {
	Root *Node[K, V]
	n    int
}

// Size 返回节点数。
func (t *Tree[K, V]) Size() int { return t.n }

// Insert 插入或覆盖一个键，返回本次插入沿路比较的次数。
func (t *Tree[K, V]) Insert(key K, val V) int {
	if t.Root == nil {
		t.Root = &Node[K, V]{Key: key, Val: val}
		t.n++
		return 0
	}
	cur := t.Root
	cnt := 0
	for {
		cnt++
		switch {
		case key == cur.Key:
			cur.Val = val
			return cnt
		case key < cur.Key:
			if cur.Left == nil {
				cur.Left = &Node[K, V]{Key: key, Val: val}
				t.n++
				return cnt
			}
			cur = cur.Left
		default:
			if cur.Right == nil {
				cur.Right = &Node[K, V]{Key: key, Val: val}
				t.n++
				return cnt
			}
			cur = cur.Right
		}
	}
}

// Search 查找键，返回 (值, 是否命中, 比较次数)。
func (t *Tree[K, V]) Search(key K) (V, bool, int) {
	var zero V
	cur := t.Root
	cnt := 0
	for cur != nil {
		cnt++
		switch {
		case key == cur.Key:
			return cur.Val, true, cnt
		case key < cur.Key:
			cur = cur.Left
		default:
			cur = cur.Right
		}
	}
	return zero, false, cnt
}

// Height 返回树的高度（层数，空树为 0，单节点为 1）。
func Height[K cmp.Ordered, V any](n *Node[K, V]) int {
	if n == nil {
		return 0
	}
	l, r := Height(n.Left), Height(n.Right)
	if l > r {
		return l + 1
	}
	return r + 1
}

// Inorder 按中序把键写入 out（BST 的中序结果是升序）。
func Inorder[K cmp.Ordered, V any](n *Node[K, V], out *[]K) {
	if n == nil {
		return
	}
	Inorder(n.Left, out)
	*out = append(*out, n.Key)
	Inorder(n.Right, out)
}

// minNode 返回子树里最左（最小）的节点。
func minNode[K cmp.Ordered, V any](n *Node[K, V]) *Node[K, V] {
	for n.Left != nil {
		n = n.Left
	}
	return n
}

// Delete 删除键。三种情形：叶子直接摘、单孩子由其顶替、双孩子用中序后继
// 的键值顶替再删后继。返回是否真的删到了节点。
func (t *Tree[K, V]) Delete(key K) bool {
	removed := false
	t.Root = deleteRec(t.Root, key, &removed)
	if !removed {
		return false
	}
	t.n--
	return true
}

func deleteRec[K cmp.Ordered, V any](n *Node[K, V], key K, removed *bool) *Node[K, V] {
	if n == nil {
		return nil
	}
	switch {
	case key < n.Key:
		n.Left = deleteRec(n.Left, key, removed)
	case key > n.Key:
		n.Right = deleteRec(n.Right, key, removed)
	default:
		*removed = true
		// 情形一/二：缺一侧孩子，直接由另一侧顶替（含两侧都空）。
		if n.Left == nil {
			return n.Right
		}
		if n.Right == nil {
			return n.Left
		}
		// 情形三：双孩子。取右子树最小节点（中序后继）顶替，再删掉它。
		// 不能用「随便找个后继换值」——必须是最左节点，换完仍满足左小右大。
		succ := minNode(n.Right)
		n.Key, n.Val = succ.Key, succ.Val
		n.Right = deleteRec(n.Right, succ.Key, removed)
	}
	return n
}

// Build 按给定顺序把键依次插入，构造一棵树（值统一为 val）。
func Build[K cmp.Ordered, V any](keys []K, val V) *Tree[K, V] {
	t := &Tree[K, V]{}
	for _, k := range keys {
		t.Insert(k, val)
	}
	return t
}

// SearchAll 逐个查找给定键，返回 (平均比较次数, 最大比较次数)。
func SearchAll[K cmp.Ordered, V any](t *Tree[K, V], keys []K) (float64, int) {
	total := 0
	max := 0
	for _, k := range keys {
		_, _, cnt := t.Search(k)
		total += cnt
		if cnt > max {
			max = cnt
		}
	}
	if len(keys) == 0 {
		return 0, 0
	}
	return float64(total) / float64(len(keys)), max
}
