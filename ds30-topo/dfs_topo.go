package ds30

// 颜色：0=白（未访问），1=灰（在递归栈上），2=黑（已完成）
type DFSEvent struct {
	Kind        string `json:"kind"` // enter / finish
	Node        int    `json:"node"`
	Color       []int  `json:"color"`
	Stack       []int  `json:"stack"`
	FinishOrder []int  `json:"finishOrder"`
}

type DFSResult struct {
	Events      []DFSEvent `json:"events"`
	VisitOrder  []int      `json:"visitOrder"`
	FinishOrder []int      `json:"finishOrder"`
	Topo        []int      `json:"topo"` // FinishOrder 的逆序
}

// DFSTopoTrace 用三色 DFS 求逆后序；按编号升序遍历邻接表，保证结果确定。
func DFSTopoTrace(n int, edges []Edge) DFSResult {
	adj := BuildAdj(n, edges)
	color := make([]int, n)
	stack := make([]int, 0)
	res := DFSResult{
		Events:      []DFSEvent{},
		VisitOrder:  []int{},
		FinishOrder: []int{},
		Topo:        []int{},
	}
	var dfs func(u int)
	dfs = func(u int) {
		color[u] = 1
		stack = append(stack, u)
		res.VisitOrder = append(res.VisitOrder, u)
		res.Events = append(res.Events, DFSEvent{
			Kind: "enter", Node: u,
			Color: copyInts(color), Stack: copyInts(stack),
			FinishOrder: copyInts(res.FinishOrder),
		})
		for _, v := range adj[u] {
			if color[v] == 0 {
				dfs(v)
			}
		}
		stack = stack[:len(stack)-1]
		color[u] = 2
		res.FinishOrder = append(res.FinishOrder, u)
		res.Events = append(res.Events, DFSEvent{
			Kind: "finish", Node: u,
			Color: copyInts(color), Stack: copyInts(stack),
			FinishOrder: copyInts(res.FinishOrder),
		})
	}
	for i := 0; i < n; i++ {
		if color[i] == 0 {
			dfs(i)
		}
	}
	for i := len(res.FinishOrder) - 1; i >= 0; i-- {
		res.Topo = append(res.Topo, res.FinishOrder[i])
	}
	return res
}

// DFSTopoOrder 只求顺序，供 benchmark 使用。
func DFSTopoOrder(n int, edges []Edge) []int {
	adj := BuildAdj(n, edges)
	color := make([]int, n)
	finish := make([]int, 0, n)
	var dfs func(u int)
	dfs = func(u int) {
		color[u] = 1
		for _, v := range adj[u] {
			if color[v] == 0 {
				dfs(v)
			}
		}
		color[u] = 2
		finish = append(finish, u)
	}
	for i := 0; i < n; i++ {
		if color[i] == 0 {
			dfs(i)
		}
	}
	for i, j := 0, len(finish)-1; i < j; i, j = i+1, j-1 {
		finish[i], finish[j] = finish[j], finish[i]
	}
	return finish
}
