package main

import (
	"fmt"
	"os"

	ds30 "ds30-topo"
)

func fmtInts(a []int) string {
	out := ""
	for i, x := range a {
		if i > 0 {
			out += " "
		}
		out += fmt.Sprintf("%d", x)
	}
	return out
}

func fmtEdges(a []ds30.Edge) string {
	out := ""
	for i, e := range a {
		if i > 0 {
			out += " "
		}
		out += fmt.Sprintf("%d->%d", e.From, e.To)
	}
	return out
}

func main() {
	t := ds30.BuildTrace()
	fmt.Printf("N %d\n", t.N)
	fmt.Printf("EDGES %s\n", fmtEdges(t.MainEdges))
	fmt.Printf("INIT_INDEG %s\n", fmtInts(t.Kahn.InitIndeg))
	fmt.Printf("INIT_QUEUE %s\n", fmtInts(t.Kahn.InitQueue))
	for i, s := range t.Kahn.Steps {
		fmt.Printf("KAHN_STEP %d out=%d indegAfter=%s zeroed=%s queueAfter=%s\n",
			i+1, s.Out, fmtInts(s.IndegAfter), fmtInts(s.Zeroed), fmtInts(s.QueueAfter))
	}
	fmt.Printf("KAHN_ORDER %s complete=%v\n", fmtInts(t.Kahn.Order), t.Kahn.Complete)
	fmt.Printf("DFS_VISIT %s\n", fmtInts(t.DFS.VisitOrder))
	fmt.Printf("DFS_FINISH %s\n", fmtInts(t.DFS.FinishOrder))
	fmt.Printf("DFS_TOPO %s\n", fmtInts(t.DFS.Topo))
	fmt.Printf("CYCLE_EDGE %d->%d\n", t.CycleEdge.From, t.CycleEdge.To)
	fmt.Printf("CYCLIC_INIT_QUEUE %s\n", fmtInts(t.CyclicKahn.InitQueue))
	fmt.Printf("CYCLIC_KAHN_ORDER %s\n", fmtInts(t.CyclicKahn.Order))
	fmt.Printf("CYCLIC_REMAINING %s\n", fmtInts(t.CyclicKahn.Remaining))
	fmt.Printf("CYCLIC_KAHN_COMPLETE %v\n", t.CyclicKahn.Complete)
	fmt.Printf("CYCLE_FOUND %v back=%d->%d path=%s\n",
		t.Cycle.Found, t.Cycle.BackEdge.From, t.Cycle.BackEdge.To, fmtInts(t.Cycle.Cycle))
	fmt.Printf("CYCLE_STEPS %d\n", len(t.Cycle.Steps))
	cntBack, cntTree, cntCross := 0, 0, 0
	for _, k := range t.Cycle.EdgeKind {
		switch k {
		case "back":
			cntBack++
		case "tree":
			cntTree++
		case "cross":
			cntCross++
		}
	}
	fmt.Printf("CYCLE_KIND_COUNT back=%d tree=%d cross=%d\n", cntBack, cntTree, cntCross)
	fmt.Printf("VISITED_ONLY dag=%d cyclic=%d\n", t.VisitedOnlyDAG, t.VisitedOnlyCycle)
	fmt.Printf("SAME_TOPO %v\n", fmtInts(t.Kahn.Order) == fmtInts(t.DFS.Topo))
	if err := ds30.WriteTrace("trace.json"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
