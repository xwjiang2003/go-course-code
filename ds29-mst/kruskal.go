package ds29

import "sort"

type KruskalStep struct {
	Idx        int    `json:"idx"`
	U          int    `json:"u"`
	V          int    `json:"v"`
	W          int    `json:"w"`
	Accepted   bool   `json:"accepted"`
	Reason     string `json:"reason"`
	CompBefore int    `json:"compBefore"`
	CompAfter  int    `json:"compAfter"`
	Groups     []int  `json:"groups"`
}

type KruskalResult struct {
	Sorted      []Edge        `json:"sorted"`
	Steps       []KruskalStep `json:"steps"`
	Tree        []Edge        `json:"tree"`
	Total       int           `json:"total"`
	Checks      int           `json:"checks"`
	Rejected    int           `json:"rejected"`
	Finds       int           `json:"finds"`
	Unions      int           `json:"unions"`
	EarlyStop   bool          `json:"earlyStop"`
	FinalGroups []int         `json:"finalGroups"`
}

// SortEdges 按权重、端点升序稳定排序，同时供 probe 对照边集。
func SortEdges(edges []Edge) []Edge {
	out := append([]Edge(nil), edges...)
	sort.Slice(out, func(i, j int) bool {
		if out[i].W != out[j].W {
			return out[i].W < out[j].W
		}
		if out[i].U != out[j].U {
			return out[i].U < out[j].U
		}
		return out[i].V < out[j].V
	})
	return out
}

func KruskalTrace(g *Graph) KruskalResult {
	sorted := SortEdges(g.Edges)
	uf := NewUF(g.N)
	res := KruskalResult{Sorted: sorted, Tree: []Edge{}}
	for i, e := range sorted {
		before := uf.Comps
		ok := uf.Union(e.U, e.V)
		groups := uf.Groups()
		if ok {
			res.Tree = append(res.Tree, Edge{e.U, e.V, e.W})
			res.Total += e.W
			res.Steps = append(res.Steps, KruskalStep{
				Idx: i, U: e.U, V: e.V, W: e.W, Accepted: true, Reason: "merge",
				CompBefore: before, CompAfter: uf.Comps, Groups: groups,
			})
			if len(res.Tree) == g.N-1 {
				res.Checks = i + 1
				res.EarlyStop = true
				break
			}
		} else {
			res.Rejected++
			res.Steps = append(res.Steps, KruskalStep{
				Idx: i, U: e.U, V: e.V, W: e.W, Accepted: false, Reason: "cycle",
				CompBefore: before, CompAfter: uf.Comps, Groups: groups,
			})
		}
	}
	if res.Checks == 0 {
		res.Checks = len(res.Steps)
	}
	res.FinalGroups = uf.Groups()
	res.Finds, res.Unions = uf.Finds, uf.Unions
	return res
}
