package main

import (
	"fmt"

	"ds29-mst"
)

func fmtEdges(es []ds29.Edge) string {
	out := ""
	for i, e := range es {
		if i > 0 {
			out += ","
		}
		out += fmt.Sprintf("%d-%d(%d)", e.U, e.V, e.W)
	}
	return out
}

func fmtSorted(es []ds29.Edge) string {
	out := ""
	for i, e := range es {
		if i > 0 {
			out += ","
		}
		out += fmt.Sprintf("%d-%d:%d", e.U, e.V, e.W)
	}
	return out
}

func main() {
	g := ds29.MainGraph()
	kr := ds29.KruskalTrace(g)
	pr := ds29.PrimTrace(g, 0)
	dd, dp, dt, dtotal := ds29.DijkstraTree(g, 0)

	fmt.Printf("MAIN nodes=%d edges=%d\n", g.N, len(g.Edges))
	fmt.Printf("SORTED %s\n", fmtSorted(kr.Sorted))
	for _, st := range kr.Steps {
		fmt.Printf("KRUSKAL_STEP %d %d-%d(%d) %s comps=%d->%d groups=%v\n",
			st.Idx+1, st.U, st.V, st.W, st.Reason, st.CompBefore, st.CompAfter, st.Groups)
	}
	fmt.Printf("KRUSKAL total=%d checks=%d rejected=%d finds=%d unions=%d earlyStop=%v tree=%s\n",
		kr.Total, kr.Checks, kr.Rejected, kr.Finds, kr.Unions, kr.EarlyStop, fmtEdges(kr.Tree))
	for _, st := range pr.Steps {
		fmt.Printf("PRIM_STEP %d %d-%d(%d) inTree=%v cross=%s\n",
			st.Round, st.Chosen.U, st.Chosen.V, st.Chosen.W, st.InTree, fmtEdges(st.CrossBefore))
	}
	fmt.Printf("PRIM total=%d pushes=%d pops=%d stales=%d tree=%s\n",
		pr.Total, pr.Pushes, pr.Pops, pr.Stales, fmtEdges(pr.Tree))
	fmt.Printf("DIJK_TREE dist=%v prev=%v tree=%s total=%d\n", dd, dp, fmtEdges(dt), dtotal)
	a := ds29.SortEdges(kr.Tree)
	b := ds29.SortEdges(pr.Tree)
	same := fmt.Sprintf("%v", a) == fmt.Sprintf("%v", b)
	fmt.Printf("SAME_TREE %v\n", same)
	fmt.Printf("DIFF_FROM_DIJK %v\n", fmt.Sprintf("%v", a) != fmt.Sprintf("%v", ds29.SortEdges(dt)))
	if err := ds29.WriteTrace("trace.json"); err != nil {
		panic(err)
	}
}
