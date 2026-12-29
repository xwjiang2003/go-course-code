package ds30

// KahnStep 记录 Kahn 算法一轮出队的完整状态，供画面按帧真回放。
type KahnStep struct {
	QueueBefore []int  `json:"queueBefore"`
	Out         int    `json:"out"`
	IndegBefore []int  `json:"indegBefore"`
	IndegAfter  []int  `json:"indegAfter"`
	Removed     []Edge `json:"removed"`
	Zeroed      []int  `json:"zeroed"`
	QueueAfter  []int  `json:"queueAfter"`
	Order       []int  `json:"order"`
}

type KahnResult struct {
	InitIndeg []int      `json:"initIndeg"`
	InitQueue []int      `json:"initQueue"`
	Steps     []KahnStep `json:"steps"`
	Order     []int      `json:"order"`
	Remaining []int      `json:"remaining"`
	Complete  bool       `json:"complete"`
}

func copyInts(a []int) []int {
	out := make([]int, len(a))
	copy(out, a)
	return out
}

// KahnTrace 用 FIFO 队列求拓扑序；若出队数 < n，则图中存在环。
func KahnTrace(n int, edges []Edge) KahnResult {
	ind := Indegrees(n, edges)
	adj := BuildAdj(n, edges)
	q := make([]int, 0, n)
	for i := 0; i < n; i++ {
		if ind[i] == 0 {
			q = append(q, i)
		}
	}
	res := KahnResult{
		InitIndeg: copyInts(ind),
		InitQueue: copyInts(q),
		Steps:     []KahnStep{},
		Order:     []int{},
	}
	for head := 0; head < len(q); head++ {
		u := q[head]
		before := copyInts(ind)
		qBefore := copyInts(q[head:])
		removed := make([]Edge, 0)
		zeroed := make([]int, 0)
		for _, v := range adj[u] {
			removed = append(removed, Edge{From: u, To: v})
			ind[v]--
			if ind[v] == 0 {
				q = append(q, v)
				zeroed = append(zeroed, v)
			}
		}
		res.Order = append(res.Order, u)
		res.Steps = append(res.Steps, KahnStep{
			QueueBefore: qBefore,
			Out:         u,
			IndegBefore: before,
			IndegAfter:  copyInts(ind),
			Removed:     removed,
			Zeroed:      zeroed,
			QueueAfter:  copyInts(q[head+1:]),
			Order:       copyInts(res.Order),
		})
	}
	done := make([]bool, n)
	for _, u := range res.Order {
		done[u] = true
	}
	res.Remaining = []int{}
	for i := 0; i < n; i++ {
		if !done[i] {
			res.Remaining = append(res.Remaining, i)
		}
	}
	res.Complete = len(res.Order) == n
	return res
}

// KahnOrder 只求顺序，供 benchmark 使用。
func KahnOrder(n int, edges []Edge) []int {
	ind := Indegrees(n, edges)
	adj := BuildAdj(n, edges)
	q := make([]int, 0, n)
	order := make([]int, 0, n)
	for i := 0; i < n; i++ {
		if ind[i] == 0 {
			q = append(q, i)
		}
	}
	for head := 0; head < len(q); head++ {
		u := q[head]
		order = append(order, u)
		for _, v := range adj[u] {
			ind[v]--
			if ind[v] == 0 {
				q = append(q, v)
			}
		}
	}
	return order
}
