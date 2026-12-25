package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"slices"

	ds26 "ds26-search"
)

const DEMO_MAXVAL = 10

var DEMO = []int{7, 2, 9, 4, 1, 8, 3, 6}
var TS = []int{3, 8, 11, 5, 6, 13}

type TraceFile struct {
	Demo    []int             `json:"demo"`
	K       int               `json:"k"`
	MaxVal  int               `json:"maxVal"`
	Insert  []ds26.InsertStep `json:"insert"`
	Heap    []ds26.HeapStep   `json:"heap"`
	Select  []ds26.SelectStep `json:"select"`
	Count   []ds26.CountStep  `json:"count"`
	TopK    map[string][]int  `json:"topK"`
	TwoSum  []int             `json:"twosum"`
	Target  int               `json:"target"`
	TSSteps []ds26.TwoSumStep `json:"tsSteps"`
	TSPair  []int             `json:"tsPair"`
}

func main() {
	k := 3
	// 四种 Top-K 同语义对照
	sorted := ds26.SortTopK(DEMO, k)
	heapOut := ds26.HeapTopK(DEMO, k)
	quickOut := ds26.QuickSelectTopK(DEMO, k)
	countOut, err := ds26.CountTopK(DEMO, k, DEMO_MAXVAL)
	if err != nil {
		panic(err)
	}
	want := []int{9, 8, 7}
	for name, got := range map[string][]int{
		"SortTopK": sorted, "HeapTopK": heapOut, "QuickSelectTopK": quickOut, "CountTopK": countOut,
	} {
		if !slices.Equal(got, want) {
			panic(fmt.Sprintf("%s = %v, want %v", name, got, want))
		}
	}
	kth, ok := ds26.KthLargest(DEMO, k)
	if !ok || kth != 7 {
		panic(fmt.Sprintf("KthLargest = %d,%v", kth, ok))
	}
	kthTrace, selectSteps := ds26.QuickSelectTrace(DEMO, k)
	if kthTrace != kth {
		panic("QuickSelectTrace mismatch")
	}

	_, insertSteps, insertCmp := ds26.InsertionSortTrace(DEMO)
	_, heapSteps, heapCmp, heapSwapped := ds26.HeapTopKTrace(DEMO, k)
	_, countSteps := ds26.CountTopKTrace(DEMO, k, DEMO_MAXVAL)

	target := 24
	i1, j1, naiveCmp := ds26.TwoSumNaive(TS, target)
	i2, j2, mapLookups := ds26.TwoSumMap(TS, target)
	ti, tj, tsSteps := ds26.TwoSumMapTrace(TS, target)
	if i1 != 2 || j1 != 5 || i2 != 2 || j2 != 5 || ti != 2 || tj != 5 {
		panic(fmt.Sprintf("TwoSum mismatch: %d,%d / %d,%d / %d,%d", i1, j1, i2, j2, ti, tj))
	}

	// 值域断崖：M=1000 可分配，M=100000000 直接拒绝
	_, errSmall := ds26.CountTopK(DEMO, k, 1000)
	_, errHuge := ds26.CountTopK(DEMO, k, 100000000)
	if errSmall != nil || errHuge != ds26.ErrValueRangeTooWide {
		panic("value range guard failed")
	}

	// n=100000 的固定随机数据，比较次数对照
	rng := rand.New(rand.NewSource(42))
	big := make([]int, 100000)
	for i := range big {
		big[i] = rng.Intn(1000000)
	}
	_, _, bigNaive := ds26.TwoSumNaive(big[:10000], 1999999)
	_, _, bigMap := ds26.TwoSumMap(big[:10000], 1999999)

	fmt.Println("=== DEMO ===")
	fmt.Printf("DEMO=%v K=%d MAXVAL=%d TOPK=%v KTH=%d\n", DEMO, k, DEMO_MAXVAL, want, kth)
	fmt.Printf("INSERT rounds=%d cmp=%d\n", len(insertSteps), insertCmp)
	fmt.Printf("HEAP cmp=%d replace=%d steps=%d\n", heapCmp, heapSwapped, len(heapSteps))
	fmt.Printf("SELECT rounds=%d pivot_first=%d\n", len(selectSteps), selectSteps[0].Pivot)
	fmt.Printf("COUNT buckets=%d steps=%d\n", DEMO_MAXVAL+1, len(countSteps))
	fmt.Println("=== TWO_SUM ===")
	fmt.Printf("TS=%v target=%d pair=(2,5) naive_cmp=%d map_lookups=%d trace_steps=%d\n", TS, target, naiveCmp, mapLookups, len(tsSteps))
	fmt.Printf("BIG10000 naive_cmp=%d map_lookups=%d\n", bigNaive, bigMap)
	fmt.Println("=== VALUE_RANGE ===")
	fmt.Printf("M=1000 ok=%v M=100000000 err=%v alloc_int64_bytes=%d\n", errSmall == nil, errHuge, (100000000+1)*8)

	tf := TraceFile{
		Demo: DEMO, K: k, MaxVal: DEMO_MAXVAL,
		Insert: insertSteps, Heap: heapSteps, Select: selectSteps, Count: countSteps,
		TopK:   map[string][]int{"sort": sorted, "heap": heapOut, "quick": quickOut, "count": countOut},
		TwoSum: TS, Target: target, TSSteps: tsSteps, TSPair: []int{ti, tj},
	}
	b, err := json.MarshalIndent(tf, "", "  ")
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile("trace.json", b, 0644); err != nil {
		panic(err)
	}
	fmt.Println("TRACE written: trace.json")
}
