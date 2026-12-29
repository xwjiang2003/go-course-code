package main

import (
	"fmt"
	"os"
	"strings"

	ds28 "ds28-shortest"
)

func arr(a []int) string {
	s := make([]string, len(a))
	for i, v := range a {
		s[i] = fmt.Sprintf("%d", v)
	}
	return "[" + strings.Join(s, " ") + "]"
}

func main() {
	mg := ds28.MainGraph()
	md := ds28.DijkstraNaiveTrace(mg, 0)
	mh := ds28.DijkstraHeapTrace(mg, 0)

	fmt.Printf("MAIN dist=%s prev=%s order=%s scans=%d\n",
		arr(md.Dist), arr(md.Prev), arr(md.Order), md.Scans)
	fmt.Printf("MAIN_HEAP dist=%s prev=%s order=%s pushes=%d pops=%d stales=%d relaxOK=%d\n",
		arr(mh.Dist), arr(mh.Prev), arr(mh.Order), mh.Pushes, mh.Pops, mh.Stales, mh.RelaxOK)
	fmt.Printf("MAIN_PATH %s\n", arr(ds28.RestorePath(mh.Prev, 0, 5)))

	for _, rd := range md.Rounds {
		ups := []string{}
		for _, st := range rd.Relax {
			if st.Updated {
				ups = append(ups, fmt.Sprintf("%d->%d:%d->%d", st.From, st.To, st.Old, st.New))
			}
		}
		fmt.Printf("ROUND %d lock=%d dist=%s ups=%s\n", rd.Round+1, rd.Locked, arr(rd.Dist), strings.Join(ups, ","))
	}

	ng := ds28.NegGraph()
	nd := ds28.DijkstraNaiveTrace(ng, 0)
	nb := ds28.BellmanFordTrace(ng, 0)
	refused := []string{}
	for _, rd := range nd.Rounds {
		for _, st := range rd.Relax {
			if st.Refused {
				refused = append(refused, fmt.Sprintf("%d->%d:%d<%d", st.From, st.To, st.New, st.Old))
			}
		}
	}
	fmt.Printf("NEG_DIJ dist=%s prev=%s order=%s refused=%s\n",
		arr(nd.Dist), arr(nd.Prev), arr(nd.Order), strings.Join(refused, ","))
	fmt.Printf("NEG_BF dist=%s prev=%s negCycle=%v checks=%d\n",
		arr(nb.Dist), arr(nb.Prev), nb.NegCycle, nb.Checks)
	for _, rd := range nb.Rounds {
		fmt.Printf("NEG_ROUND %d changed=%v check=%v dist=%s\n",
			rd.Round, rd.Changed, rd.IsCheck, arr(rd.Dist))
	}
	fmt.Printf("NEG_PATH %s\n", arr(ds28.RestorePath(nb.Prev, 0, 3)))

	cg := ds28.NegCycleGraph()
	cb := ds28.BellmanFordTrace(cg, 0)
	fmt.Printf("CYCLE negCycle=%v rounds=%d checks=%d lastChanged=%v\n",
		cb.NegCycle, len(cb.Rounds), cb.Checks, cb.Rounds[len(cb.Rounds)-1].Changed)

	if err := ds28.WriteTrace("trace.json"); err != nil {
		fmt.Fprintf(os.Stderr, "write trace: %v\n", err)
		os.Exit(1)
	}
}
