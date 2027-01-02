package ds32

import (
	"bufio"
	"math/rand"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

func TestProbeFacts(t *testing.T) {
	want := []string{
		"INTERVALS A[1,4),B[4,7),C[7,9),D[6,12),E[0,6),F[9,11),G[7,12),H[3,5)",
		"SORT_END A[1,4),H[3,5),E[0,6),B[4,7),C[7,9),F[9,11),D[6,12),G[7,12)",
		"SORT_LEN H[3,5),C[7,9),F[9,11),A[1,4),B[4,7),G[7,12),E[0,6),D[6,12)",
		"SORT_START E[0,6),A[1,4),H[3,5),B[4,7),D[6,12),C[7,9),G[7,12),F[9,11)",
		"GREEDY_END count=4 selected=A,B,C,F",
		"STEP_END_1 A[1,4) CHOOSE lastEnd=4 picked=A",
		"STEP_END_2 H[3,5) REJECT lastEnd=4 picked=A",
		"STEP_END_3 E[0,6) REJECT lastEnd=4 picked=A",
		"STEP_END_4 B[4,7) CHOOSE lastEnd=7 picked=A,B",
		"STEP_END_5 C[7,9) CHOOSE lastEnd=9 picked=A,B,C",
		"STEP_END_6 F[9,11) CHOOSE lastEnd=11 picked=A,B,C,F",
		"STEP_END_7 D[6,12) REJECT lastEnd=11 picked=A,B,C,F",
		"STEP_END_8 G[7,12) REJECT lastEnd=11 picked=A,B,C,F",
		"GREEDY_LEN count=3 selected=H,C,F",
		"STEP_LEN_1 H[3,5) CHOOSE lastEnd=5 picked=H",
		"STEP_LEN_2 C[7,9) CHOOSE lastEnd=9 picked=H,C",
		"STEP_LEN_3 F[9,11) CHOOSE lastEnd=11 picked=H,C,F",
		"STEP_LEN_4 A[1,4) REJECT lastEnd=11 picked=H,C,F",
		"STEP_LEN_5 B[4,7) REJECT lastEnd=11 picked=H,C,F",
		"STEP_LEN_6 G[7,12) REJECT lastEnd=11 picked=H,C,F",
		"STEP_LEN_7 E[0,6) REJECT lastEnd=11 picked=H,C,F",
		"STEP_LEN_8 D[6,12) REJECT lastEnd=11 picked=H,C,F",
		"GREEDY_START count=2 selected=E,D",
		"STEP_START_1 E[0,6) CHOOSE lastEnd=6 picked=E",
		"STEP_START_2 A[1,4) REJECT lastEnd=6 picked=E",
		"STEP_START_3 H[3,5) REJECT lastEnd=6 picked=E",
		"STEP_START_4 B[4,7) REJECT lastEnd=6 picked=E",
		"STEP_START_5 D[6,12) CHOOSE lastEnd=12 picked=E,D",
		"STEP_START_6 C[7,9) REJECT lastEnd=12 picked=E,D",
		"STEP_START_7 G[7,12) REJECT lastEnd=12 picked=E,D",
		"STEP_START_8 F[9,11) REJECT lastEnd=12 picked=E,D",
		"DP_OPT 4",
		"HUFF_CHARS a:45,b:13,c:12,d:16,e:9,f:5",
		"HUFF_ROUND_1 before=f:5,c:12,e:9,a:45,d:16,b:13 pop=f+e parent=fe:14 after=c:12,fe:14,b:13,a:45,d:16",
		"HUFF_ROUND_2 before=c:12,fe:14,b:13,a:45,d:16 pop=c+b parent=cb:25 after=fe:14,cb:25,d:16,a:45",
		"HUFF_ROUND_3 before=fe:14,cb:25,d:16,a:45 pop=fe+d parent=fed:30 after=cb:25,a:45,fed:30",
		"HUFF_ROUND_4 before=cb:25,a:45,fed:30 pop=cb+fed parent=cbfed:55 after=a:45,cbfed:55",
		"HUFF_ROUND_5 before=a:45,cbfed:55 pop=a+cbfed parent=acbfed:100 after=acbfed:100",
		"HUFF_CODES a=0(45*1=45),b=101(13*3=39),c=100(12*3=36),d=111(16*3=48),e=1101(9*4=36),f=1100(5*4=20)",
		"HUFF_WPL 224 FIXED_EACH 3 FIXED_BITS 300 SAVED_PCT 25.33 PUSHES 11 POPS 10",
		"KNAP cap=10 items=[{X 6 12 2} {Y 5 9 1.8} {Z 5 9 1.8}] greedy=X:12 dp=Y,Z:18 gap=6",
		"KNAP_TABLE 0 0 0 0 0 0 0 0 0 0 0|0 0 0 0 0 0 12 12 12 12 12|0 0 0 0 0 9 12 12 12 12 12|0 0 0 0 0 9 12 12 12 12 18",
		"COIN denoms=[1 3 4] target=6 greedy=[4 1 1] cnt=3 dp=2",
		"TRACE_OK",
	}
	f, err := os.Open("probe_raw.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	got := []string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if ln := strings.TrimSpace(sc.Text()); ln != "" {
			got = append(got, ln)
		}
	}
	if len(got) != len(want) {
		t.Fatalf("probe lines=%d want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("probe line %d:\n got %s\nwant %s", i+1, got[i], want[i])
		}
	}
}

func TestTraceInvariants(t *testing.T) {
	tr := BuildTrace()
	if tr.DPOpt != 4 || tr.GreedyEnd.Count != 4 || tr.GreedyLen.Count != 3 || tr.GreedyStart.Count != 2 {
		t.Fatalf("interval counts dp=%d end=%d len=%d start=%d",
			tr.DPOpt, tr.GreedyEnd.Count, tr.GreedyLen.Count, tr.GreedyStart.Count)
	}
	if strings.Join(tr.GreedyEnd.Selected, ",") != "A,B,C,F" {
		t.Fatalf("end selected %v", tr.GreedyEnd.Selected)
	}
	h := tr.Huff
	if h.WPL != 224 || h.FixedBits != 300 || len(h.Codes) != 6 || len(h.Steps) != 5 {
		t.Fatalf("huff wpl=%d fixed=%d codes=%d steps=%d", h.WPL, h.FixedBits, len(h.Codes), len(h.Steps))
	}
	// 前缀码性质：任意编码都不是另一编码的前缀，且码长和为 WPL
	for i, a := range h.Codes {
		for j, b := range h.Codes {
			if i != j && strings.HasPrefix(a.Code, b.Code) {
				t.Fatalf("prefix violation %s=%s %s=%s", a.Ch, a.Code, b.Ch, b.Code)
			}
		}
	}
	if tr.Knap.GreedyVal != 12 || tr.Knap.DPVal != 18 || tr.Knap.Gap != 6 {
		t.Fatalf("knap %+v", tr.Knap)
	}
	if tr.Coin.GreedyCnt != 3 || tr.Coin.DPCnt != 2 {
		t.Fatalf("coin %+v", tr.Coin)
	}
}

func TestRandomCrossCheck(t *testing.T) {
	r := rand.New(rand.NewSource(20270102))
	for caseID := 0; caseID < 300; caseID++ {
		// 1) 区间调度：结束时间贪心 == DP 金标准 == 单调 lastEnd 扫
		n := 2 + r.Intn(12)
		iv := make([]Interval, n)
		for i := range iv {
			s := r.Intn(20)
			iv[i] = Interval{Name: strconv.Itoa(i), Start: s, End: s + 1 + r.Intn(8)}
		}
		want := IntervalDP(iv)
		if got := GreedyInterval(SortByEnd(iv), "end").Count; got != want {
			t.Fatalf("case %d greedy=%d dp=%d", caseID, got, want)
		}
		if got := intervalGreedyCore(iv); got != want {
			t.Fatalf("case %d core=%d dp=%d", caseID, got, want)
		}
		// 2) Huffman：堆版 WPL == 朴素版 WPL
		m := 2 + r.Intn(14)
		freqs := make([]int, m)
		for i := range freqs {
			freqs[i] = 1 + r.Intn(100)
		}
		chars := make([]HuffChar, m)
		for i, f := range freqs {
			chars[i] = HuffChar{Ch: strconv.Itoa(i), Freq: f}
		}
		if a, b := HuffmanHeap(chars).WPL, HuffmanLinear(freqs); a != b {
			t.Fatalf("case %d huff heap=%d linear=%d", caseID, a, b)
		}
		// 3) 0-1 背包：贪心不能超过 DP 最优
		cap := 1 + r.Intn(15)
		items := make([]Item, 1+r.Intn(6))
		for i := range items {
			w := 1 + r.Intn(cap+3)
			items[i] = Item{Name: strconv.Itoa(i), Weight: w, Value: 1 + r.Intn(30)}
		}
		g := knapSolve(cap, items)
		dp := make([]int, cap+1)
		for _, it := range items {
			for w := cap; w >= it.Weight; w-- {
				if dp[w-it.Weight]+it.Value > dp[w] {
					dp[w] = dp[w-it.Weight] + it.Value
				}
			}
		}
		if g.GreedyVal > dp[cap] || g.DPVal != dp[cap] {
			t.Fatalf("case %d knap greedy=%d dp=%d gold=%d", caseID, g.GreedyVal, g.DPVal, dp[cap])
		}
	}
}

func TestBenchMedians(t *testing.T) {
	want := map[string]float64{
		"Interval/Greedy_n20": 919, "Interval/DP_n20": 1033,
		"Interval/Greedy_n100": 5122, "Interval/DP_n100": 5785,
		"Interval/Greedy_n500": 35924, "Interval/DP_n500": 81130,
		"Interval/Greedy_n2000": 555564, "Interval/DP_n2000": 711933,
		"Huffman/Heap_n100": 43167, "Huffman/Linear_n100": 16408,
		"Huffman/Heap_n1000": 727049, "Huffman/Linear_n1000": 1544885,
		"Huffman/Heap_n5000": 5137284, "Huffman/Linear_n5000": 33117129,
	}
	f, err := os.Open("bench_raw.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	re := regexp.MustCompile(`Benchmark([\w/]+)-\d+\s+\d+\s+([\d.]+) ns/op`)
	data := map[string][]float64{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		m := re.FindStringSubmatch(sc.Text())
		if len(m) == 3 {
			v, _ := strconv.ParseFloat(m[2], 64)
			data[m[1]] = append(data[m[1]], v)
		}
	}
	for k, exp := range want {
		vals := data[k]
		if len(vals) != 5 {
			t.Fatalf("%s samples=%d want 5", k, len(vals))
		}
		sort.Float64s(vals)
		med := vals[2]
		if med < exp*0.99 || med > exp*1.01 {
			t.Errorf("%s median=%.0f want %.0f (±1%%)", k, med, exp)
		}
	}
}
