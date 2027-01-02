package main

import (
	"fmt"
	"os"
	"strings"

	ds32 "ds32-greedy"
)

func fmtIV(a []ds32.Interval) string {
	out := make([]string, 0, len(a))
	for _, e := range a {
		out = append(out, fmt.Sprintf("%s[%d,%d)", e.Name, e.Start, e.End))
	}
	return strings.Join(out, ",")
}

func fmtBrief(a []ds32.HNodeBrief) string {
	out := make([]string, 0, len(a))
	for _, n := range a {
		out = append(out, fmt.Sprintf("%s:%d", n.Label, n.Freq))
	}
	return strings.Join(out, ",")
}

func printGreedy(r ds32.IntervalResult) {
	fmt.Printf("GREEDY_%s count=%d selected=%s\n",
		strings.ToUpper(r.Strategy), r.Count, strings.Join(r.Selected, ","))
	for _, st := range r.Steps {
		verdict := "REJECT"
		if st.Chosen {
			verdict = "CHOOSE"
		}
		fmt.Printf("  STEP_%s_%d %s[%d,%d) %s lastEnd=%d picked=%s\n",
			strings.ToUpper(r.Strategy), st.Idx+1, st.Name, st.Start, st.End,
			verdict, st.LastEnd, strings.Join(st.Selected, ","))
	}
}

func main() {
	t := ds32.BuildTrace()
	fmt.Println("INTERVALS", fmtIV(t.Intervals))
	fmt.Println("SORT_END", fmtIV(t.ByEnd))
	fmt.Println("SORT_LEN", fmtIV(t.ByLen))
	fmt.Println("SORT_START", fmtIV(t.ByStart))
	printGreedy(t.GreedyEnd)
	printGreedy(t.GreedyLen)
	printGreedy(t.GreedyStart)
	fmt.Printf("DP_OPT %d\n", t.DPOpt)

	h := t.Huff
	chars := make([]string, 0, len(h.Chars))
	for _, c := range h.Chars {
		chars = append(chars, fmt.Sprintf("%s:%d", c.Ch, c.Freq))
	}
	fmt.Println("HUFF_CHARS", strings.Join(chars, ","))
	for _, st := range h.Steps {
		fmt.Printf("HUFF_ROUND_%d before=%s pop=%s+%s parent=%s:%d after=%s\n",
			st.Round, fmtBrief(st.HeapBefore), st.A.Label, st.B.Label,
			st.Parent.Label, st.Parent.Freq, fmtBrief(st.HeapAfter))
	}
	codes := make([]string, 0, len(h.Codes))
	for _, c := range h.Codes {
		codes = append(codes, fmt.Sprintf("%s=%s(%d*%d=%d)", c.Ch, c.Code, c.Freq, c.Bits, c.Freq*c.Bits))
	}
	fmt.Println("HUFF_CODES", strings.Join(codes, ","))
	fmt.Printf("HUFF_WPL %d FIXED_EACH %d FIXED_BITS %d SAVED_PCT %.2f PUSHES %d POPS %d\n",
		h.WPL, h.FixedEach, h.FixedBits, h.SavedPct, h.Pushes, h.Pops)

	k := t.Knap
	fmt.Printf("KNAP cap=%d items=%v greedy=%s:%d dp=%s:%d gap=%d\n",
		k.Capacity, k.Items, strings.Join(k.GreedyPick, ","), k.GreedyVal,
		strings.Join(k.DPPick, ","), k.DPVal, k.Gap)
	rows := make([]string, 0, len(k.Table))
	for _, row := range k.Table {
		cells := make([]string, 0, len(row))
		for _, v := range row {
			cells = append(cells, fmt.Sprintf("%d", v))
		}
		rows = append(rows, strings.Join(cells, " "))
	}
	fmt.Println("KNAP_TABLE", strings.Join(rows, "|"))
	c := t.Coin
	fmt.Printf("COIN denoms=%v target=%d greedy=%v cnt=%d dp=%d\n",
		c.Denoms, c.Target, c.Greedy, c.GreedyCnt, c.DPCnt)

	if err := ds32.WriteTrace("trace.json"); err != nil {
		fmt.Fprintln(os.Stderr, "TRACE_ERR", err)
		os.Exit(1)
	}
	fmt.Println("TRACE_OK")
}
