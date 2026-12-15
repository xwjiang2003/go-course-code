package balance

// rbColor 红黑树节点颜色。
type rbColor bool

const (
	rbRed   rbColor = true
	rbBlack rbColor = false
)

type rbNode struct {
	Key    int
	Color  rbColor
	Left   *rbNode
	Right  *rbNode
	Parent *rbNode
}

// rbNil 黑色哨兵，简化边界处理。
var rbNil = &rbNode{Color: rbBlack}

// RbTree 精简红黑树：只实现插入修复（变色 + 旋转），供性质实测，不供业务使用。
type RbTree struct {
	Root      *rbNode
	Rotations int
	Recolors  int
}

func (t *RbTree) rotateLeft(x *rbNode) {
	y := x.Right
	x.Right = y.Left
	if y.Left != rbNil {
		y.Left.Parent = x
	}
	y.Parent = x.Parent
	if x.Parent == rbNil {
		t.Root = y
	} else if x == x.Parent.Left {
		x.Parent.Left = y
	} else {
		x.Parent.Right = y
	}
	y.Left = x
	x.Parent = y
	t.Rotations++
}

func (t *RbTree) rotateRight(y *rbNode) {
	x := y.Left
	y.Left = x.Right
	if x.Right != rbNil {
		x.Right.Parent = y
	}
	x.Parent = y.Parent
	if y.Parent == rbNil {
		t.Root = x
	} else if y == y.Parent.Right {
		y.Parent.Right = x
	} else {
		y.Parent.Left = x
	}
	x.Right = y
	y.Parent = x
	t.Rotations++
}

// init 把零值 Root(nil) 归一为黑色哨兵，避免遍历时 nil 解引用。
func (t *RbTree) init() {
	if t.Root == nil {
		t.Root = rbNil
	}
}

// Insert 按红黑树规则插入并修复。
func (t *RbTree) Insert(key int) {
	t.init()
	z := &rbNode{Key: key, Color: rbRed, Left: rbNil, Right: rbNil}
	y := rbNil
	x := t.Root
	for x != rbNil {
		y = x
		if key < x.Key {
			x = x.Left
		} else if key > x.Key {
			x = x.Right
		} else {
			return // 去重
		}
	}
	z.Parent = y
	if y == rbNil {
		t.Root = z
	} else if key < y.Key {
		y.Left = z
	} else {
		y.Right = z
	}
	t.insertFix(z)
}

func (t *RbTree) insertFix(z *rbNode) {
	for z.Parent.Color == rbRed {
		if z.Parent == z.Parent.Parent.Left {
			y := z.Parent.Parent.Right // 叔叔
			if y.Color == rbRed {
				z.Parent.Color = rbBlack
				y.Color = rbBlack
				z.Parent.Parent.Color = rbRed
				t.Recolors += 3
				z = z.Parent.Parent
			} else {
				if z == z.Parent.Right {
					z = z.Parent
					t.rotateLeft(z)
				}
				z.Parent.Color = rbBlack
				z.Parent.Parent.Color = rbRed
				t.Recolors += 2
				t.rotateRight(z.Parent.Parent)
			}
		} else {
			y := z.Parent.Parent.Left
			if y.Color == rbRed {
				z.Parent.Color = rbBlack
				y.Color = rbBlack
				z.Parent.Parent.Color = rbRed
				t.Recolors += 3
				z = z.Parent.Parent
			} else {
				if z == z.Parent.Left {
					z = z.Parent
					t.rotateRight(z)
				}
				z.Parent.Color = rbBlack
				z.Parent.Parent.Color = rbRed
				t.Recolors += 2
				t.rotateLeft(z.Parent.Parent)
			}
		}
	}
	t.Root.Color = rbBlack
}

// Search 返回 (是否命中, 比较次数)。
func (t *RbTree) Search(key int) (bool, int) {
	t.init()
	n := t.Root
	cmp := 0
	for n != rbNil {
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

// PathStats 返回根到所有叶子（NIL 哨兵）路径的 (最短节点数, 最长节点数)，不含 NIL。
func (t *RbTree) PathStats() (int, int) {
	t.init()
	if t.Root == rbNil {
		return 0, 0
	}
	minD, maxD := int(^uint(0)>>1), 0
	var walk func(*rbNode, int)
	walk = func(n *rbNode, depth int) {
		if n == rbNil {
			if depth < minD {
				minD = depth
			}
			if depth > maxD {
				maxD = depth
			}
			return
		}
		walk(n.Left, depth+1)
		walk(n.Right, depth+1)
	}
	walk(t.Root, 1)
	return minD, maxD
}

func (t *RbTree) Height() int {
	_, maxD := t.PathStats()
	return maxD
}

func (t *RbTree) Size() int {
	t.init()
	c := 0
	var walk func(*rbNode)
	walk = func(n *rbNode) {
		if n == rbNil {
			return
		}
		c++
		walk(n.Left)
		walk(n.Right)
	}
	walk(t.Root)
	return c
}

// CheckProperties 校验红黑树核心性质：根黑、无红红相邻、各路径黑高一致、BST 有序。
func (t *RbTree) CheckProperties() (bool, []string) {
	t.init()
	errs := []string{}
	if t.Root != rbNil && t.Root.Color != rbBlack {
		errs = append(errs, "root is not black")
	}
	const lo0 = -1 << 40
	const hi0 = 1 << 40
	var walk func(*rbNode, int, int) int // 返回该子树路径黑高（含 NIL 的 1）
	walk = func(n *rbNode, lo, hi int) int {
		if n == rbNil {
			return 1
		}
		if n.Key <= lo || n.Key >= hi {
			errs = append(errs, "BST order violated")
		}
		if n.Color == rbRed && (n.Left.Color == rbRed || n.Right.Color == rbRed) {
			errs = append(errs, "red node has red child")
		}
		bh := 0
		if n.Color == rbBlack {
			bh = 1
		}
		lbh := walk(n.Left, lo, n.Key)
		rbh := walk(n.Right, n.Key, hi)
		if lbh != rbh {
			errs = append(errs, "black height mismatch")
		}
		return bh + lbh
	}
	walk(t.Root, lo0, hi0)
	return len(errs) == 0, errs
}
