package ds28

// RelaxStep 记录一次边松弛的逐位结果，供画面真实回放。
type RelaxStep struct {
	Round   int   `json:"round"`
	From    int   `json:"from"`
	To      int   `json:"to"`
	W       int   `json:"w"`
	Old     int   `json:"old"`
	New     int   `json:"new"`
	Updated bool  `json:"updated"`
	Refused bool  `json:"refused"` // 目标已锁定但满足松弛条件：负权反悔
	Dist    []int `json:"dist"`
	Prev    []int `json:"prev"`
}

// DijkRound 记录朴素 Dijkstra 一轮：锁定一个点并松弛它的出边。
type DijkRound struct {
	Round     int         `json:"round"`
	Locked    int         `json:"locked"`
	Dist      []int       `json:"dist"`
	Prev      []int       `json:"prev"`
	LockedSet []int       `json:"lockedSet"`
	Relax     []RelaxStep `json:"relax"`
}

// DijkResult 是朴素 Dijkstra 的完整输出。
type DijkResult struct {
	Dist   []int       `json:"dist"`
	Prev   []int       `json:"prev"`
	Order  []int       `json:"order"`
	Rounds []DijkRound `json:"rounds"`
	Scans  int         `json:"scans"`
}

// Relax 是全部最短路算法共用的唯一动作：若经 u 到 v 更短，就更新 dist[v] 与 prev[v]。
// 返回是否发生了更新；u 不可达时什么都不做。
func Relax(dist, prev []int, u, v, w int) bool {
	if dist[u] == INF {
		return false
	}
	if dist[u]+w < dist[v] {
		dist[v] = dist[u] + w
		prev[v] = u
		return true
	}
	return false
}

// DijkstraNaiveTrace 用 O(n²) 扫描找最小，逐轮记录锁定与松弛。
// locked[v] 为真的节点不会被再次更新；负权反例里这类拒绝会被记为 Refused。
func DijkstraNaiveTrace(g *Graph, src int) DijkResult {
	n := g.N
	dist := make([]int, n)
	prev := make([]int, n)
	for i := range dist {
		dist[i] = INF
		prev[i] = -1
	}
	dist[src] = 0
	locked := make([]bool, n)
	res := DijkResult{Order: []int{}, Rounds: []DijkRound{}}

	for round := 0; round < n; round++ {
		u, best := -1, INF
		for i := 0; i < n; i++ { // 朴素扫描：每轮扫满 n 个节点
			res.Scans++
			if !locked[i] && dist[i] < best {
				best, u = dist[i], i
			}
		}
		if u == -1 {
			break
		}
		locked[u] = true
		res.Order = append(res.Order, u)
		ls := []int{}
		for i, ok := range locked {
			if ok {
				ls = append(ls, i)
			}
		}
		rd := DijkRound{
			Round: round, Locked: u, Dist: CloneDist(dist),
			Prev: ClonePrev(prev), LockedSet: ls, Relax: []RelaxStep{},
		}
		for _, e := range g.Adj[u] {
			v, w := e.To, e.W
			old := dist[v]
			cand := INF
			if dist[u] != INF {
				cand = dist[u] + w
			}
			step := RelaxStep{
				Round: round, From: u, To: v, W: w,
				Old: old, New: cand, Dist: CloneDist(dist), Prev: ClonePrev(prev),
			}
			if locked[v] {
				if cand < old {
					step.Refused = true
				}
			} else if Relax(dist, prev, u, v, w) {
				step.Updated = true
			}
			step.Dist, step.Prev = CloneDist(dist), ClonePrev(prev)
			rd.Relax = append(rd.Relax, step)
		}
		rd.Dist, rd.Prev = CloneDist(dist), ClonePrev(prev)
		res.Rounds = append(res.Rounds, rd)
	}
	res.Dist, res.Prev = CloneDist(dist), ClonePrev(prev)
	return res
}
