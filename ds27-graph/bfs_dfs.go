package ds27

import "slices"

// BFSStep 是 BFS 的一轮真实状态快照。
type BFSStep struct {
	Round     int   `json:"round"`
	Pop       int   `json:"pop"`       // -1 表示初始化，尚未出队
	Queue     []int `json:"queue"`     // 本轮结束时的队列（队头在左）
	Visited   []int `json:"visited"`   // 0/1，入队时即置 1
	Depth     []int `json:"depth"`     // -1 表示未到达
	Added     []int `json:"added"`     // 本轮新入队的节点
	Neighbors []int `json:"neighbors"` // 本轮出队节点扫描到的邻居
}

// BFSTrace 逐轮回放 BFS，访问标记在「入队时」打，避免重复入队。
func BFSTrace(g *Graph, start int) []BFSStep {
	visited := make([]int, g.N)
	depth := make([]int, g.N)
	for i := range depth {
		depth[i] = -1
	}
	queue := []int{start}
	visited[start] = 1
	depth[start] = 0
	steps := []BFSStep{{
		Round: 0, Pop: -1,
		Queue: slices.Clone(queue), Visited: slices.Clone(visited),
		Depth: slices.Clone(depth),
	}}
	round := 0
	for len(queue) > 0 {
		round++
		u := queue[0]
		queue = queue[1:]
		added := []int{}
		neighbors := slices.Clone(g.Adj[u])
		for _, v := range g.Adj[u] {
			if visited[v] == 0 {
				visited[v] = 1
				depth[v] = depth[u] + 1
				queue = append(queue, v)
				added = append(added, v)
			}
		}
		steps = append(steps, BFSStep{
			Round: round, Pop: u,
			Queue: slices.Clone(queue), Visited: slices.Clone(visited),
			Depth: slices.Clone(depth), Added: added, Neighbors: neighbors,
		})
	}
	return steps
}

// BFSOrder 返回 BFS 访问顺序（出队顺序）。
func BFSOrder(g *Graph, start int) []int {
	steps := BFSTrace(g, start)
	order := make([]int, 0, g.N)
	for _, s := range steps {
		if s.Pop >= 0 {
			order = append(order, s.Pop)
		}
	}
	return order
}

// DFSStep 是 DFS 的一次进栈或出栈快照。
type DFSStep struct {
	Round   int    `json:"round"`
	Node    int    `json:"node"`
	Action  string `json:"action"` // "enter" / "exit"
	Stack   []int  `json:"stack"`
	Visited []int  `json:"visited"`
	Path    []int  `json:"path"` // 当前递归路径（红色活跃边）
}

// DFSTrace 逐帧回放递归 DFS，访问标记在「进入节点时」打。
func DFSTrace(g *Graph, start int) []DFSStep {
	visited := make([]int, g.N)
	stack := []int{}
	path := []int{}
	steps := []DFSStep{}
	round := 0
	var dfs func(u int)
	dfs = func(u int) {
		round++
		visited[u] = 1
		stack = append(stack, u)
		path = append(path, u)
		steps = append(steps, DFSStep{
			Round: round, Node: u, Action: "enter",
			Stack: slices.Clone(stack), Visited: slices.Clone(visited), Path: slices.Clone(path),
		})
		for _, v := range g.Adj[u] {
			if visited[v] == 0 {
				dfs(v)
			}
		}
		round++
		stack = stack[:len(stack)-1]
		path = path[:len(path)-1]
		steps = append(steps, DFSStep{
			Round: round, Node: u, Action: "exit",
			Stack: slices.Clone(stack), Visited: slices.Clone(visited), Path: slices.Clone(path),
		})
	}
	dfs(start)
	return steps
}

// DFSOrder 返回 DFS 首次进入节点的顺序。
func DFSOrder(g *Graph, start int) []int {
	order := []int{}
	for _, s := range DFSTrace(g, start) {
		if s.Action == "enter" {
			order = append(order, s.Node)
		}
	}
	return order
}

// CycleCheck 是一次「检查某条边是否构成回边」的快照。
type CycleCheck struct {
	Round  int    `json:"round"`
	From   int    `json:"from"`
	To     int    `json:"to"`
	Parent int    `json:"parent"` // 无向图父节点；有向图 -1
	Color  []int  `json:"color"`  // 0=白 1=灰 2=黑
	Result string `json:"result"` // "tree" / "skip" / "backedge"
	Cycle  []int  `json:"cycle"`  // 成环时给出环上的节点序列
}

// CycleUndirectedTrace 用 DFS + parent 在无向图里找环：
// 遇到已访问且不是父节点的邻居，就是回边。
func CycleUndirectedTrace(g *Graph, start int) []CycleCheck {
	color := make([]int, g.N) // 0白 1灰 2黑
	parent := make([]int, g.N)
	for i := range parent {
		parent[i] = -1
	}
	checks := []CycleCheck{}
	round := 0
	stackPath := []int{}
	found := false
	var dfs func(u int)
	dfs = func(u int) {
		color[u] = 1
		stackPath = append(stackPath, u)
		for _, v := range g.Adj[u] {
			if found {
				break
			}
			round++
			ck := CycleCheck{
				Round: round, From: u, To: v, Parent: parent[u],
				Color: slices.Clone(color), Result: "skip",
			}
			switch {
			case color[v] == 0:
				parent[v] = u
				ck.Result = "tree"
				checks = append(checks, ck)
				dfs(v)
			case v != parent[u]:
				ck.Result = "backedge"
				// 沿 parent 从 u 回溯到 v，拼出环节点序列
				ring := []int{v}
				for x := u; x != v && x != -1; x = parent[x] {
					ring = append(ring, x)
				}
				ring = append(ring, v)
				ck.Cycle = ring
				checks = append(checks, ck)
				found = true
			default:
				checks = append(checks, ck)
			}
		}
		color[u] = 2
		stackPath = stackPath[:len(stackPath)-1]
	}
	dfs(start)
	for s := 0; s < g.N && !found; s++ {
		if color[s] == 0 {
			dfs(s)
		}
	}
	return checks
}

// CycleDirectedTrace 用三色标记在有向图里找环：遇到灰色节点就是回边。
// start >= 0 时从指定节点先开始 DFS，便于定点演示某条回边。
func CycleDirectedTrace(g *Graph, start int) []CycleCheck {
	color := make([]int, g.N) // 0白 1灰 2黑
	checks := []CycleCheck{}
	round := 0
	found := false
	var dfs func(u int)
	dfs = func(u int) {
		color[u] = 1
		for _, v := range g.Adj[u] {
			if found {
				break
			}
			round++
			ck := CycleCheck{
				Round: round, From: u, To: v, Parent: -1,
				Color: slices.Clone(color), Result: "skip",
			}
			switch color[v] {
			case 0:
				ck.Result = "tree"
				checks = append(checks, ck)
				dfs(v)
			case 1:
				ck.Result = "backedge"
				ck.Cycle = []int{v, u, v}
				checks = append(checks, ck)
				found = true
			default:
				checks = append(checks, ck)
			}
		}
		color[u] = 2
	}
	if start >= 0 && start < g.N {
		dfs(start)
	}
	for i := 0; i < g.N && !found; i++ {
		if color[i] == 0 {
			dfs(i)
		}
	}
	return checks
}
