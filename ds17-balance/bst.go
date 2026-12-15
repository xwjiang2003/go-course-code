package balance

// BstNode 朴素 BST 节点（第 16 集退化对照用）。
type BstNode struct {
	Key   int
	Left  *BstNode
	Right *BstNode
}

// BstTree 无自平衡的二叉搜索树。
type BstTree struct {
	Root *BstNode
}

func (t *BstTree) Insert(key int) {
	if t.Root == nil {
		t.Root = &BstNode{Key: key}
		return
	}
	n := t.Root
	for {
		if key < n.Key {
			if n.Left == nil {
				n.Left = &BstNode{Key: key}
				return
			}
			n = n.Left
		} else if key > n.Key {
			if n.Right == nil {
				n.Right = &BstNode{Key: key}
				return
			}
			n = n.Right
		} else {
			return
		}
	}
}

// Search 返回 (是否命中, 比较次数)。
func (t *BstTree) Search(key int) (bool, int) {
	n := t.Root
	cmp := 0
	for n != nil {
		cmp++
		if key == n.Key {
			return true, cmp
		}
		if key < n.Key {
			n = n.Left
		} else {
			n = n.Right
		}
	}
	return false, cmp
}

func (t *BstTree) Height() int {
	var depth func(*BstNode) int
	depth = func(n *BstNode) int {
		if n == nil {
			return 0
		}
		return max(depth(n.Left), depth(n.Right)) + 1
	}
	return depth(t.Root)
}
