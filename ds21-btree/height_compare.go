package bptree

// BSTHeight 返回装 n 个键的平衡二叉树高度（层数）：ceil(log2(n+1))。
// 二叉树一个节点一个键，每个内部节点一次磁盘读 → 高度约等于读盘次数。
func BSTHeight(n int) int {
	if n <= 0 {
		return 0
	}
	h := 0
	cap := 1
	for cap < n+1 {
		cap *= 2
		h++
	}
	return h
}

// BPlusHeight 返回阶数 order 的 B+ 树装 n 个键需要的理论高度（层数），
// 按最大扇出 order+1 估算，只讲数量级不深挖公式。
func BPlusHeight(n, order int) int {
	if n <= 0 {
		return 0
	}
	h := 0
	fanout := 1
	for fanout < n {
		fanout *= order + 1
		h++
	}
	return h
}

// BSTRangeIO 模拟平衡二叉树范围查询的节点访问数：
// 定位区间起点要沿一条根到叶的路径（约 h 次），中序遍历 r 个键每个键一次，
// 再加回溯栈的开销（约 h 次）。每个节点按一个磁盘页计。
func BSTRangeIO(n, r int) int {
	return BSTHeight(n)*2 + r
}
