package balance

import "fmt"

// AvlNode AVL 节点：key 键，Height 子树高度。
type AvlNode struct {
	Key    int
	Val    int
	Left   *AvlNode
	Right  *AvlNode
	Height int
}

// AvlTree 任意节点左右子树高度差（平衡因子）绝对值 ≤ 1 的 BST。
type AvlTree struct {
	Root      *AvlNode
	Rotations int      // 累计旋转次数（一次双旋记 2）
	RotLog    []string // 旋转类型序列：LL / RR / LR / RL
	RotDetail []string // 每次旋转的平衡因子变化，如 "LL bf:+2 -> 0"
}

func avlH(n *AvlNode) int {
	if n == nil {
		return 0
	}
	return n.Height
}

// avlBF 平衡因子 = 左高 - 右高。
func avlBF(n *AvlNode) int {
	if n == nil {
		return 0
	}
	return avlH(n.Left) - avlH(n.Right)
}

func avlFix(n *AvlNode) {
	if n == nil {
		return
	}
	l, r := avlH(n.Left), avlH(n.Right)
	if l > r {
		n.Height = l + 1
	} else {
		n.Height = r + 1
	}
}

func (t *AvlTree) rotateRight(y *AvlNode) *AvlNode {
	x := y.Left
	y.Left = x.Right
	x.Right = y
	avlFix(y)
	avlFix(x)
	t.Rotations++
	return x
}

func (t *AvlTree) rotateLeft(x *AvlNode) *AvlNode {
	y := x.Right
	x.Right = y.Left
	y.Left = x
	avlFix(x)
	avlFix(y)
	t.Rotations++
	return y
}

// Insert 插入或更新键，失衡时按 LL/RR/LR/RL 四种情形旋转。
func (t *AvlTree) Insert(key, val int) {
	t.Root = t.insert(t.Root, key, val)
}

func (t *AvlTree) insert(n *AvlNode, key, val int) *AvlNode {
	if n == nil {
		return &AvlNode{Key: key, Val: val, Height: 1}
	}
	if key < n.Key {
		n.Left = t.insert(n.Left, key, val)
	} else if key > n.Key {
		n.Right = t.insert(n.Right, key, val)
	} else {
		n.Val = val
		return n
	}
	avlFix(n)
	bf := avlBF(n)

	var newRoot *AvlNode
	switch {
	case bf > 1 && key < n.Left.Key: // LL：左子的左侧插入
		t.RotLog = append(t.RotLog, "LL")
		newRoot = t.rotateRight(n)
	case bf < -1 && key > n.Right.Key: // RR：右子的右侧插入
		t.RotLog = append(t.RotLog, "RR")
		newRoot = t.rotateLeft(n)
	case bf > 1 && key > n.Left.Key: // LR：左子的右侧插入，先左旋左子再右旋
		t.RotLog = append(t.RotLog, "LR")
		n.Left = t.rotateLeft(n.Left)
		newRoot = t.rotateRight(n)
	case bf < -1 && key < n.Right.Key: // RL：右子的左侧插入，先右旋右子再左旋
		t.RotLog = append(t.RotLog, "RL")
		n.Right = t.rotateRight(n.Right)
		newRoot = t.rotateLeft(n)
	default:
		return n
	}
	t.RotDetail = append(t.RotDetail, fmt.Sprintf("%s bf:%+d -> %+d", t.RotLog[len(t.RotLog)-1], bf, avlBF(newRoot)))
	return newRoot
}

// Search 返回 (值, 是否命中, 比较次数)。
func (t *AvlTree) Search(key int) (int, bool, int) {
	n := t.Root
	cmp := 0
	for n != nil {
		cmp++
		if key == n.Key {
			return n.Val, true, cmp
		}
		if key < n.Key {
			n = n.Left
		} else {
			n = n.Right
		}
	}
	return 0, false, cmp
}

func (t *AvlTree) Height() int { return avlH(t.Root) }

func (t *AvlTree) Size() int {
	c := 0
	var walk func(*AvlNode)
	walk = func(n *AvlNode) {
		if n == nil {
			return
		}
		c++
		walk(n.Left)
		walk(n.Right)
	}
	walk(t.Root)
	return c
}

func (t *AvlTree) Inorder() []int {
	out := []int{}
	var walk func(*AvlNode)
	walk = func(n *AvlNode) {
		if n == nil {
			return
		}
		walk(n.Left)
		out = append(out, n.Key)
		walk(n.Right)
	}
	walk(t.Root)
	return out
}

// CheckBalance 校验 AVL 不变式：每个节点 |bf| ≤ 1 且 Height 字段与子树一致。
func (t *AvlTree) CheckBalance() (bool, int) {
	bad := 0
	var walk func(*AvlNode)
	walk = func(n *AvlNode) {
		if n == nil {
			return
		}
		bf := avlBF(n)
		if bf > 1 || bf < -1 {
			bad++
		}
		want := max(avlH(n.Left), avlH(n.Right)) + 1
		if n.Height != want {
			bad++
		}
		walk(n.Left)
		walk(n.Right)
	}
	walk(t.Root)
	return bad == 0, bad
}
