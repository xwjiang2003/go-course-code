// Package tree 二叉树遍历实现与调用栈观测。
package tree

// Node 二叉树节点。
type Node struct {
	Val         int
	Left, Right *Node
}

// BuildSampleTree 构造 7 节点完全二叉树：
//
//	     1
//	   /   \
//	  2     3
//	 / \   / \
//	4   5 6   7
func BuildSampleTree() *Node {
	n := func(v int) *Node { return &Node{Val: v} }
	root := n(1)
	root.Left, root.Right = n(2), n(3)
	root.Left.Left, root.Left.Right = n(4), n(5)
	root.Right.Left, root.Right.Right = n(6), n(7)
	return root
}

// BuildSkewChain 构造 depth 层左斜链 1 -> 2 -> ... -> depth。
func BuildSkewChain(depth int) *Node {
	var root *Node
	for v := depth; v >= 1; v-- {
		root = &Node{Val: v, Left: root}
	}
	return root
}

// depthMeter 记录遍历过程中的栈深峰值（递归的隐式栈 / 迭代的显式栈）。
type depthMeter struct {
	cur  int
	peak int
}

func (m *depthMeter) push() {
	m.cur++
	if m.cur > m.peak {
		m.peak = m.cur
	}
}

func (m *depthMeter) pop() { m.cur-- }

// --- 递归版（带栈深观测） ---

func preRec(node *Node, out []int, m *depthMeter) []int {
	if node == nil {
		return out
	}
	m.push()
	out = append(out, node.Val)
	out = preRec(node.Left, out, m)
	out = preRec(node.Right, out, m)
	m.pop()
	return out
}

func inRec(node *Node, out []int, m *depthMeter) []int {
	if node == nil {
		return out
	}
	m.push()
	out = inRec(node.Left, out, m)
	out = append(out, node.Val)
	out = inRec(node.Right, out, m)
	m.pop()
	return out
}

func postRec(node *Node, out []int, m *depthMeter) []int {
	if node == nil {
		return out
	}
	m.push()
	out = postRec(node.Left, out, m)
	out = postRec(node.Right, out, m)
	out = append(out, node.Val)
	m.pop()
	return out
}

// PreorderRecursive 递归前序，返回结果序列与最大递归深度（=树高）。
func PreorderRecursive(root *Node) ([]int, int) {
	m := &depthMeter{}
	out := preRec(root, make([]int, 0, 8), m)
	return out, m.peak
}

// InorderRecursive 递归中序。
func InorderRecursive(root *Node) ([]int, int) {
	m := &depthMeter{}
	out := inRec(root, make([]int, 0, 8), m)
	return out, m.peak
}

// PostorderRecursive 递归后序。
func PostorderRecursive(root *Node) ([]int, int) {
	m := &depthMeter{}
	out := postRec(root, make([]int, 0, 8), m)
	return out, m.peak
}

// PreorderIterative 迭代前序：显式栈，根-左-右入栈（右先入、左后入）。
func PreorderIterative(root *Node) ([]int, int) {
	if root == nil {
		return nil, 0
	}
	st := []*Node{root}
	peak := 1
	out := make([]int, 0, 8)
	for len(st) > 0 {
		nd := st[len(st)-1]
		st = st[:len(st)-1]
		out = append(out, nd.Val)
		if nd.Right != nil {
			st = append(st, nd.Right)
		}
		if nd.Left != nil {
			st = append(st, nd.Left)
		}
		if len(st) > peak {
			peak = len(st)
		}
	}
	return out, peak
}

// InorderIterative 迭代中序：先一路压左链，再弹栈访问。
func InorderIterative(root *Node) ([]int, int) {
	st := []*Node{}
	peak := 0
	out := make([]int, 0, 8)
	cur := root
	for cur != nil || len(st) > 0 {
		for cur != nil {
			st = append(st, cur)
			if len(st) > peak {
				peak = len(st)
			}
			cur = cur.Left
		}
		cur = st[len(st)-1]
		st = st[:len(st)-1]
		out = append(out, cur.Val)
		cur = cur.Right
	}
	return out, peak
}

// PostorderIterative 后序迭代：根-右-左入栈后反转，得到左-右-根。
func PostorderIterative(root *Node) ([]int, int) {
	if root == nil {
		return nil, 0
	}
	st := []*Node{root}
	peak := 1
	out := make([]int, 0, 8)
	for len(st) > 0 {
		n := st[len(st)-1]
		st = st[:len(st)-1]
		out = append(out, n.Val)
		if n.Left != nil {
			st = append(st, n.Left)
		}
		if n.Right != nil {
			st = append(st, n.Right)
		}
		if len(st) > peak {
			peak = len(st)
		}
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, peak
}
