package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	ds31 "ds31-bfs"
)

func main() {
	t := ds31.BuildTrace()
	fmt.Printf("WORDS %d %s\n", len(t.Words), strings.Join(t.Words, " "))
	fmt.Printf("EDGES %d\n", ds31.EdgeCount(t.Adj))
	for _, w := range t.Words {
		fmt.Printf("ADJ %s %s\n", w, strings.Join(t.Adj[w], " "))
	}
	fmt.Printf("PAIR_COMPARES %d WILD_COMPARES %d BUCKETS %d\n",
		t.PairCompares, t.WildCompares, t.Buckets)
	for _, pat := range []string{"*ot", "*og", "d*g", "*it"} {
		g := append([]string(nil), t.BucketOf[pat]...)
		sort.Strings(g)
		fmt.Printf("BUCKET %s %s\n", pat, strings.Join(g, " "))
	}
	for _, lv := range t.BFS.Levels {
		fmt.Printf("BFS_LEVEL %d nodes=%s queue=%s\n",
			lv.Level, strings.Join(lv.Nodes, " "), strings.Join(lv.Queue, " "))
	}
	fmt.Printf("BFS_RESULT expanded=%d found=%v level=%d path=%s\n",
		t.BFS.Expanded, t.BFS.Found, t.BFS.Level, strings.Join(t.BFS.Path, " -> "))
	for _, rd := range t.Bi.Rounds {
		fmt.Printf("BI_ROUND %d frontAdd=%s backAdd=%s meet=%s\n",
			rd.Round, strings.Join(rd.FrontAdd, " "), strings.Join(rd.BackAdd, " "), rd.Meet)
	}
	fmt.Printf("BI_RESULT expanded=%d found=%v meet=%s path=%s\n",
		t.Bi.Expanded, t.Bi.Found, t.Bi.Meet, strings.Join(t.Bi.Path, " -> "))
	fmt.Printf("LARGE n=%d pairCompares=%d wildCompares=%d bfsDist=%d biDist=%d bfsExpanded=%d biExpanded=%d\n",
		t.LargeN, t.LargePairCompares, t.LargeWildCompares,
		t.LargeBFSDist, t.LargeBiDist, t.LargeBFSExpanded, t.LargeBiExpanded)
	if err := ds31.WriteTrace("trace.json"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
