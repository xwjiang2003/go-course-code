package ds28

import "container/heap"

// Item 是小根堆里的一个条目；同一节点可能因 dist 变小被多次入堆。
type Item struct {
	Node int `json:"node"`
	Dist int `json:"dist"`
}

// ItemHeap 实现 container/heap.Interface，复用第 18 集的小根堆原语。
type ItemHeap []Item

func (h ItemHeap) Len() int           { return len(h) }
func (h ItemHeap) Less(i, j int) bool { return h[i].Dist < h[j].Dist }
func (h ItemHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *ItemHeap) Push(x any)        { *h = append(*h, x.(Item)) }
func (h *ItemHeap) Pop() any {
	old := *h
	n := len(old)
	it := old[n-1]
	*h = old[:n-1]
	return it
}
func (h ItemHeap) Clone() []Item { return append([]Item(nil), h...) }

// HeapStep 记录一次入堆/出堆/过期丢弃。
type HeapStep struct {
	Seq    int    `json:"seq"`
	Action string `json:"action"` // push / pop / stale
	Node   int    `json:"node"`
	Dist   int    `json:"dist"`
	Heap   []Item `json:"heap"`
	DistV  []int  `json:"distV"`
	Prev   []int  `json:"prev"`
}

// DijkstraHeapResult 是堆优化 Dijkstra 的完整输出。
type DijkstraHeapResult struct {
	Dist    []int      `json:"dist"`
	Prev    []int      `json:"prev"`
	Order   []int      `json:"order"`
	Pushes  int        `json:"pushes"`
	Pops    int        `json:"pops"`
	Stales  int        `json:"stales"`
	RelaxOK int        `json:"relaxOK"`
	Steps   []HeapStep `json:"steps"`
}

// DijkstraHeapTrace 用小根堆代替 O(n²) 扫描，靠 lazy deletion 处理重复入堆。
func DijkstraHeapTrace(g *Graph, src int) DijkstraHeapResult {
	n := g.N
	dist := make([]int, n)
	prev := make([]int, n)
	for i := range dist {
		dist[i] = INF
		prev[i] = -1
	}
	dist[src] = 0
	h := &ItemHeap{}
	heap.Init(h)
	res := DijkstraHeapResult{Order: []int{}, Steps: []HeapStep{}}
	seq := 0
	push := func(u, d int) {
		heap.Push(h, Item{Node: u, Dist: d})
		res.Pushes++
		seq++
		res.Steps = append(res.Steps, HeapStep{
			Seq: seq, Action: "push", Node: u, Dist: d,
			Heap: h.Clone(), DistV: CloneDist(dist), Prev: ClonePrev(prev),
		})
	}
	push(src, 0)

	for h.Len() > 0 {
		it := heap.Pop(h).(Item)
		res.Pops++
		seq++
		res.Steps = append(res.Steps, HeapStep{
			Seq: seq, Action: "pop", Node: it.Node, Dist: it.Dist,
			Heap: h.Clone(), DistV: CloneDist(dist), Prev: ClonePrev(prev),
		})
		if it.Dist > dist[it.Node] { // 过期条目：已有更短距离入堆，直接丢弃
			res.Stales++
			res.Steps[len(res.Steps)-1].Action = "stale"
			continue
		}
		res.Order = append(res.Order, it.Node)
		for _, e := range g.Adj[it.Node] {
			cand := dist[it.Node] + e.W
			if cand < dist[e.To] {
				dist[e.To] = cand
				prev[e.To] = it.Node
				res.RelaxOK++
				push(e.To, cand)
			}
		}
	}
	res.Dist, res.Prev = CloneDist(dist), ClonePrev(prev)
	return res
}
