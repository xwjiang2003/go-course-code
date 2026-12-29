package ds30

// CycleStep 记录三色环检测每一步看到的边及其分类，供画面回放。
type CycleStep struct {
	Color     []int  `json:"color"`
	Stack     []int  `json:"stack"`
	From      int    `json:"from"`
	To        int    `json:"to"`
	Kind      string `json:"kind"`  // tree / back / cross
	Cycle     []int  `json:"cycle"` // 仅 back 时非空，形如 [0,5,0]
	BackFound bool   `json:"backFound"`
}

type CycleResult struct {
	Steps    []CycleStep `json:"steps"`
	Found    bool        `json:"found"`
	BackEdge Edge        `json:"backEdge"`
	Cycle    []int       `json:"cycle"` // [0,5,0]
	EdgeKind []string    `json:"edgeKind"`
}

// DetectCycle 用三色标记找出有向图中的一条回边及环路径。
// 指向灰色节点 = 回边（有环）；指向黑色 = 交叉或前向边（不是环）；指向白色 = 树边继续递归。
func DetectCycle(n int, edges []Edge) CycleResult {
	adj := BuildAdj(n, edges)
	color := make([]int, n)
	stack := make([]int, 0)
	res := CycleResult{Steps: []CycleStep{}, EdgeKind: []string{}}

	var dfs func(u int) bool
	dfs = func(u int) bool {
		color[u] = 1
		stack = append(stack, u)
		for _, v := range adj[u] {
			kind := ""
			cycle := []int{}
			switch color[v] {
			case 0:
				kind = "tree"
				found := dfs(v)
				if found {
					return true
				}
			case 1:
				kind = "back"
				res.Found = true
				res.BackEdge = Edge{From: u, To: v}
				// 环 = 栈中从 v 到 u 的路径（v→...→u）+ 回边 u→v
				for i := len(stack) - 1; i >= 0; i-- {
					cycle = append(cycle, stack[i])
					if stack[i] == v {
						break
					}
				}
				for i, j := 0, len(cycle)-1; i < j; i, j = i+1, j-1 {
					cycle[i], cycle[j] = cycle[j], cycle[i]
				}
				cycle = append(cycle, v)
				res.Cycle = cycle
			default:
				kind = "cross"
			}
			res.EdgeKind = append(res.EdgeKind, kind)
			res.Steps = append(res.Steps, CycleStep{
				Color: copyInts(color), Stack: copyInts(stack),
				From: u, To: v, Kind: kind,
				Cycle: cycle, BackFound: kind == "back",
			})
			if kind == "back" {
				return true
			}
		}
		stack = stack[:len(stack)-1]
		color[u] = 2
		return false
	}
	for i := 0; i < n; i++ {
		if color[i] == 0 {
			if dfs(i) {
				break
			}
		}
	}
	return res
}

// VisitedOnlyReach 是「只用一个 visited 集合」的朴素遍历：
// 从每个未访问节点启动一次，只回答「全图能不能走完」，无法区分 DAG 与含环图。
func VisitedOnlyReach(n int, edges []Edge) int {
	adj := BuildAdj(n, edges)
	seen := make([]bool, n)
	cnt := 0
	for s := 0; s < n; s++ {
		if seen[s] {
			continue
		}
		q := []int{s}
		seen[s] = true
		for head := 0; head < len(q); head++ {
			u := q[head]
			cnt++
			for _, v := range adj[u] {
				if !seen[v] {
					seen[v] = true
					q = append(q, v)
				}
			}
		}
	}
	return cnt
}
