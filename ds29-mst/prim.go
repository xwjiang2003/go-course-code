package ds29

import "container/heap"

type candItem struct {
	E Edge `json:"e"`
}

type candHeap []candItem

func (h candHeap) Len() int { return len(h) }
func (h candHeap) Less(i, j int) bool {
	if h[i].E.W != h[j].E.W {
		return h[i].E.W < h[j].E.W
	}
	if h[i].E.U != h[j].E.U {
		return h[i].E.U < h[j].E.U
	}
	return h[i].E.V < h[j].E.V
}
func (h candHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *candHeap) Push(x any)   { *h = append(*h, x.(candItem)) }
func (h *candHeap) Pop() any {
	a := *h
	last := a[len(a)-1]
	*h = a[:len(a)-1]
	return last
}

type PrimStep struct {
	Round       int    `json:"round"`
	Chosen      Edge   `json:"chosen"`
	InTree      []int  `json:"inTree"`
	CrossBefore []Edge `json:"crossBefore"`
	Tree        []Edge `json:"tree"`
	Pushes      int    `json:"pushes"`
	Stales      int    `json:"stales"`
}

type PrimResult struct {
	Steps  []PrimStep `json:"steps"`
	Tree   []Edge     `json:"tree"`
	Total  int        `json:"total"`
	Pushes int        `json:"pushes"`
	Pops   int        `json:"pops"`
	Stales int        `json:"stales"`
}

func crossEdges(g *Graph, inTree []bool) []Edge {
	out := []Edge{}
	for _, e := range g.Edges {
		a, b := inTree[e.U], inTree[e.V]
		if a != b {
			out = append(out, e)
		}
	}
	return SortEdges(out)
}

// PrimTrace 从 src 出发，用小根堆维护跨割候选边；两端都已入树的堆顶按过期条目跳过。
func PrimTrace(g *Graph, src int) PrimResult {
	n := g.N
	inTree := make([]bool, n)
	inTree[src] = true
	h := &candHeap{}
	heap.Init(h)
	pushAdj := func(u int) int {
		cnt := 0
		for _, e := range g.Adj[u] {
			v := e.U + e.V - u
			if !inTree[v] {
				heap.Push(h, candItem{e})
				cnt++
			}
		}
		return cnt
	}
	res := PrimResult{Tree: []Edge{}}
	res.Pushes += pushAdj(src)

	for len(res.Tree) < n-1 && h.Len() > 0 {
		curCross := crossEdges(g, inTree)
		it := heap.Pop(h).(candItem)
		res.Pops++
		e := it.E
		if inTree[e.U] && inTree[e.V] {
			res.Stales++
			continue
		}
		res.Tree = append(res.Tree, e)
		res.Total += e.W
		added := e.V
		if inTree[e.V] {
			added = e.U
		}
		// InTree 与 CrossBefore 记录决策前的 S 集合，Chosen 恰好一端在 S 内、一端在 S 外。
		snap := make([]int, n)
		for i, b := range inTree {
			if b {
				snap[i] = 1
			}
		}
		inTree[added] = true
		treeCopy := append([]Edge(nil), res.Tree...)
		res.Steps = append(res.Steps, PrimStep{
			Round: len(res.Tree), Chosen: e, InTree: snap,
			CrossBefore: curCross, Tree: treeCopy,
			Pushes: res.Pushes, Stales: res.Stales,
		})
		res.Pushes += pushAdj(added)
	}
	return res
}
