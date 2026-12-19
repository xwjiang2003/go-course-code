// Package bptree 是一个用于讲清 B+ 树机理的简化实现：
// 顺序插入 + 中途分裂、内部节点只存分隔键、叶子存全部键值并用 next 串成链。
// 不实现删除与再平衡，只覆盖本集讲稿里的 Search / Range / 树高 / 磁盘 IO 计数。
package bptree

import "sort"

// Order 是每个节点最多容纳的键数。4KB 页 / (8B 键 + 8B 指针) = 256。
const Order = 256

// Node 同时表示内部节点与叶子节点，用 leaf 区分。
// 内部节点：keys 是分隔键（keys[i] 是 children[i+1] 的最小键），无 values / next。
// 叶子节点：keys / values 一一对应，next 指向下一个叶子。
type Node struct {
	keys     []int
	values   []int
	children []*Node
	next     *Node
	leaf     bool
}

// Tree 是一棵简化 B+ 树。
type Tree struct {
	root *Node
	size int
}

// New 返回一棵空树。
func New() *Tree {
	return &Tree{root: &Node{leaf: true}}
}

// Size 返回已插入键值对数。
func (t *Tree) Size() int { return t.size }

// Keys 返回内部节点的分隔键（只读副本，供测试与讲解用）。
func (n *Node) Keys() []int { return append([]int(nil), n.keys...) }

// IsLeaf 报告节点是否为叶子。
func (n *Node) IsLeaf() bool { return n.leaf }

// Children 返回内部节点的孩子（只读副本）。
func (n *Node) Children() []*Node { return append([]*Node(nil), n.children...) }

// searchLeaf 沿分隔键下降到 key 应落的叶子，返回叶子与访问的节点数（= 模拟磁盘读次数）。
func (t *Tree) searchLeaf(key int) (*Node, int) {
	n := t.root
	visits := 0
	for !n.leaf {
		visits++
		i := sort.SearchInts(n.keys, key)
		if i < len(n.keys) && n.keys[i] == key {
			i++ // 分隔键等于 key 时走右孩子：keys[i] 是 children[i+1] 的最小键
		}
		n = n.children[i]
	}
	return n, visits + 1
}

// Search 查找 key，返回值、是否找到、以及访问的节点数（模拟磁盘 IO 次数）。
func (t *Tree) Search(key int) (int, bool, int) {
	leaf, visits := t.searchLeaf(key)
	i := sort.SearchInts(leaf.keys, key)
	if i < len(leaf.keys) && leaf.keys[i] == key {
		return leaf.values[i], true, visits
	}
	return 0, false, visits
}

// Insert 插入或覆盖一对键值。顺序插入时走「填叶 → 满则分裂 → 向上继续分裂」的路径。
func (t *Tree) Insert(key, value int) {
	path := make([]*Node, 0, 8)
	childIdx := make([]int, 0, 8)
	n := t.root
	for !n.leaf {
		path = append(path, n)
		i := sort.SearchInts(n.keys, key)
		if i < len(n.keys) && n.keys[i] == key {
			i++
		}
		childIdx = append(childIdx, i)
		n = n.children[i]
	}

	leaf := n
	i := sort.SearchInts(leaf.keys, key)
	if i < len(leaf.keys) && leaf.keys[i] == key {
		leaf.values[i] = value
		return
	}
	leaf.keys = append(leaf.keys, 0)
	copy(leaf.keys[i+1:], leaf.keys[i:])
	leaf.keys[i] = key
	leaf.values = append(leaf.values, 0)
	copy(leaf.values[i+1:], leaf.values[i:])
	leaf.values[i] = value
	t.size++

	if len(leaf.keys) <= Order {
		return
	}
	promote, right := split(leaf)

	for len(path) > 0 {
		parent := path[len(path)-1]
		ci := childIdx[len(childIdx)-1]
		path = path[:len(path)-1]
		childIdx = childIdx[:len(childIdx)-1]

		parent.keys = append(parent.keys, 0)
		copy(parent.keys[ci+1:], parent.keys[ci:])
		parent.keys[ci] = promote
		parent.children = append(parent.children, nil)
		copy(parent.children[ci+2:], parent.children[ci+1:])
		parent.children[ci+1] = right

		if len(parent.keys) <= Order {
			return
		}
		promote, right = split(parent)
	}

	t.root = &Node{keys: []int{promote}, children: []*Node{t.root, right}}
}

// split 把满节点从中间分成左右两半，返回上提的分隔键与右节点。
func split(n *Node) (int, *Node) {
	mid := len(n.keys) / 2
	right := &Node{leaf: n.leaf}
	if n.leaf {
		right.keys = append([]int(nil), n.keys[mid:]...)
		right.values = append([]int(nil), n.values[mid:]...)
		right.next = n.next
		n.next = right
		n.keys = append([]int(nil), n.keys[:mid]...)
		n.values = append([]int(nil), n.values[:mid]...)
		return right.keys[0], right
	}
	promote := n.keys[mid]
	right.keys = append([]int(nil), n.keys[mid+1:]...)
	right.children = append([]*Node(nil), n.children[mid+1:]...)
	n.keys = append([]int(nil), n.keys[:mid]...)
	n.children = append([]*Node(nil), n.children[:mid+1]...)
	return promote, right
}

// Range 返回 [lo, hi) 内所有键，以及访问的节点数（定位起点 + 沿叶链顺序读）。
// limit>0 时最多返回 limit 个键。
func (t *Tree) Range(lo, hi int, limit int) ([]int, int) {
	leaf, visits := t.searchLeaf(lo)
	i := sort.SearchInts(leaf.keys, lo)
	out := make([]int, 0, 128)
	for leaf != nil {
		for i < len(leaf.keys) && leaf.keys[i] < hi {
			out = append(out, leaf.keys[i])
			if limit > 0 && len(out) >= limit {
				return out, visits
			}
			i++
		}
		// 当前叶子还有一个键已经 ≥ hi：说明区间到此为止，不能继续沿叶链走。
		if i < len(leaf.keys) {
			break
		}
		leaf = leaf.next
		if leaf != nil {
			visits++
		}
		i = 0
	}
	return out, visits
}

// Height 返回树高（层数）：根到最左叶经过的节点数。
func (t *Tree) Height() int {
	h := 1
	n := t.root
	for !n.leaf {
		h++
		n = n.children[0]
	}
	return h
}

// CountNodes 统计全部节点数。
func (t *Tree) CountNodes() int { return countNodes(t.root) }

func countNodes(n *Node) int {
	if n.leaf {
		return 1
	}
	c := 1
	for _, ch := range n.children {
		c += countNodes(ch)
	}
	return c
}

// CountLeaves 统计叶子节点数。
func (t *Tree) CountLeaves() int { return countLeaves(t.root) }

func countLeaves(n *Node) int {
	if n.leaf {
		return 1
	}
	c := 0
	for _, ch := range n.children {
		c += countLeaves(ch)
	}
	return c
}

// CheckLeafChain 校验叶链严格递增、无重复、且覆盖全部已插入键（本集键从 0 连续）。
func (t *Tree) CheckLeafChain() bool {
	prev := -1
	total := 0
	n := t.root
	for !n.leaf {
		n = n.children[0]
	}
	for n != nil {
		for _, k := range n.keys {
			if k <= prev {
				return false
			}
			prev = k
			total++
		}
		n = n.next
	}
	return total == t.size
}
