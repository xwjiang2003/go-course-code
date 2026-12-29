package ds28

// BFRound 记录 Bellman-Ford 一轮全边松弛。
type BFRound struct {
	Round   int         `json:"round"`
	IsCheck bool        `json:"isCheck"` // 第 n 轮：只用来检测负环
	Dist    []int       `json:"dist"`
	Prev    []int       `json:"prev"`
	Changed bool        `json:"changed"`
	Steps   []RelaxStep `json:"steps"`
}

// BFResult 是 Bellman-Ford 的完整输出。
type BFResult struct {
	Dist     []int     `json:"dist"`
	Prev     []int     `json:"prev"`
	Rounds   []BFRound `json:"rounds"`
	NegCycle bool      `json:"negCycle"`
	Checks   int       `json:"checks"`
}

// BellmanFordTrace 做 n-1 轮全边松弛，再用第 n 轮检测负环。
func BellmanFordTrace(g *Graph, src int) BFResult {
	n := g.N
	dist := make([]int, n)
	prev := make([]int, n)
	for i := range dist {
		dist[i] = INF
		prev[i] = -1
	}
	dist[src] = 0
	res := BFResult{Rounds: []BFRound{}}

	for round := 0; round < n; round++ { // round = n-1 是检测轮
		rd := BFRound{Round: round + 1, IsCheck: round == n-1, Steps: []RelaxStep{}}
		for _, e := range g.Edges {
			res.Checks++
			old := dist[e.To]
			cand := INF
			if dist[e.From] != INF {
				cand = dist[e.From] + e.W
			} else {
				cand = old // 起点不可达，本条边不产生松弛
			}
			st := RelaxStep{
				Round: round + 1, From: e.From, To: e.To, W: e.W,
				Old: old, New: cand, Dist: CloneDist(dist), Prev: ClonePrev(prev),
			}
			if Relax(dist, prev, e.From, e.To, e.W) {
				st.Updated = true
				rd.Changed = true
			}
			st.Dist, st.Prev = CloneDist(dist), ClonePrev(prev)
			rd.Steps = append(rd.Steps, st)
		}
		rd.Dist, rd.Prev = CloneDist(dist), ClonePrev(prev)
		res.Rounds = append(res.Rounds, rd)
		if round < n-1 && !rd.Changed {
			break
		}
		if rd.IsCheck && rd.Changed {
			res.NegCycle = true
		}
	}
	res.Dist, res.Prev = CloneDist(dist), ClonePrev(prev)
	return res
}

// RestorePath 沿前驱数组从终点回溯到起点，返回正向路径；不可达返回 nil。
func RestorePath(prev []int, src, dst int) []int {
	if src == dst {
		return []int{src}
	}
	rev := []int{}
	cur := dst
	seen := map[int]bool{}
	for cur != -1 && !seen[cur] {
		seen[cur] = true
		rev = append(rev, cur)
		if cur == src {
			out := make([]int, len(rev))
			for i, v := range rev {
				out[len(rev)-1-i] = v
			}
			return out
		}
		cur = prev[cur]
	}
	return nil
}
