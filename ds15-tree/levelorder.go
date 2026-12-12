package tree

// LevelOrder 层序遍历（BFS），按层分组，返回队列峰值。
func LevelOrder(root *Node) ([][]int, int) {
	if root == nil {
		return nil, 0
	}
	levels := make([][]int, 0, 4)
	q := []*Node{root}
	peak := len(q)
	for len(q) > 0 {
		sz := len(q)
		lv := make([]int, 0, sz)
		for i := 0; i < sz; i++ {
			n := q[0]
			q = q[1:]
			lv = append(lv, n.Val)
			if n.Left != nil {
				q = append(q, n.Left)
			}
			if n.Right != nil {
				q = append(q, n.Right)
			}
		}
		levels = append(levels, lv)
		if len(q) > peak {
			peak = len(q)
		}
	}
	return levels, peak
}

// FlattenLevels 把按层分组的结果拍平成一维序列。
func FlattenLevels(levels [][]int) []int {
	out := make([]int, 0, 16)
	for _, lv := range levels {
		out = append(out, lv...)
	}
	return out
}
