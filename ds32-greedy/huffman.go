package ds32

import (
	"container/heap"
	"sort"
)

// HNode 是 Huffman 森林中的一棵树（叶子或内部节点）。
// ID 身份固定，Remotion 回放时按 ID 保持节点不跳变。
type HNode struct {
	ID    int    `json:"id"`
	Label string `json:"label"`
	Freq  int    `json:"freq"`
	Ch    string `json:"ch,omitempty"`
	Code  string `json:"code,omitempty"`
	Left  *HNode `json:"left,omitempty"`
	Right *HNode `json:"right,omitempty"`
}

func (n *HNode) CloneShallow() map[string]any {
	return map[string]any{"id": n.ID, "label": n.Label, "freq": n.Freq}
}

// HNodeBrief 是堆快照里的轻量节点描述，供画面画竖列。
type HNodeBrief struct {
	ID    int    `json:"id"`
	Label string `json:"label"`
	Freq  int    `json:"freq"`
}

func brief(n *HNode) HNodeBrief { return HNodeBrief{ID: n.ID, Label: n.Label, Freq: n.Freq} }

// NodeHeap 小根堆：同第 18 集 heap.go 的 container/heap 五接口写法。
type NodeHeap []*HNode

func (h NodeHeap) Len() int { return len(h) }
func (h NodeHeap) Less(i, j int) bool {
	if h[i].Freq != h[j].Freq {
		return h[i].Freq < h[j].Freq
	}
	return h[i].Label < h[j].Label
}
func (h NodeHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *NodeHeap) Push(x any)   { *h = append(*h, x.(*HNode)) }
func (h *NodeHeap) Pop() any {
	old := *h
	n := len(old)
	v := old[n-1]
	*h = old[:n-1]
	return v
}

func (h NodeHeap) Snapshot() []HNodeBrief {
	out := make([]HNodeBrief, 0, len(h))
	for _, n := range h {
		out = append(out, brief(n))
	}
	return out
}

// HuffChar 字符频率输入。
type HuffChar struct {
	Ch   string `json:"ch"`
	Freq int    `json:"freq"`
}

// HuffCode 是最终编码表的一项。
type HuffCode struct {
	Ch   string `json:"ch"`
	Freq int    `json:"freq"`
	Code string `json:"code"`
	Bits int    `json:"bits"`
}

// HuffStep 是一轮「弹出两个最小、合并、压回」的完整快照。
type HuffStep struct {
	Round      int          `json:"round"`
	HeapBefore []HNodeBrief `json:"heapBefore"`
	A          HNodeBrief   `json:"a"`
	B          HNodeBrief   `json:"b"`
	Parent     HNodeBrief   `json:"parent"`
	HeapAfter  []HNodeBrief `json:"heapAfter"`
}

// HuffResult 是真实 Huffman 构造的全部可回放结果。
type HuffResult struct {
	Chars     []HuffChar `json:"chars"`
	Steps     []HuffStep `json:"steps"`
	Codes     []HuffCode `json:"codes"`
	Tree      *HNode     `json:"tree"`
	WPL       int        `json:"wpl"`
	FixedBits int        `json:"fixedBits"`
	FixedEach int        `json:"fixedEach"`
	SavedPct  float64    `json:"savedPct"`
	TotalFreq int        `json:"totalFreq"`
	Pushes    int        `json:"pushes"`
	Pops      int        `json:"pops"`
}

// MainHuffChars 是 6 个字符的日志频率统计（总频 100）。
func MainHuffChars() []HuffChar {
	return []HuffChar{
		{Ch: "a", Freq: 45},
		{Ch: "b", Freq: 13},
		{Ch: "c", Freq: 12},
		{Ch: "d", Freq: 16},
		{Ch: "e", Freq: 9},
		{Ch: "f", Freq: 5},
	}
}

func fillCodes(n *HNode, prefix string, out *[]HuffCode) {
	if n == nil {
		return
	}
	if n.Left == nil && n.Right == nil {
		n.Code = prefix
		*out = append(*out, HuffCode{Ch: n.Ch, Freq: n.Freq, Code: prefix, Bits: len(prefix)})
		return
	}
	fillCodes(n.Left, prefix+"0", out)
	fillCodes(n.Right, prefix+"1", out)
}

// HuffmanHeap 用小根堆构造最优前缀码，并记录每一步堆快照。
func HuffmanHeap(chars []HuffChar) HuffResult {
	res := HuffResult{Chars: append([]HuffChar(nil), chars...), Codes: []HuffCode{}}
	h := &NodeHeap{}
	heap.Init(h)
	nextID := 0
	for _, c := range chars {
		heap.Push(h, &HNode{ID: nextID, Label: c.Ch, Freq: c.Freq, Ch: c.Ch})
		nextID++
		res.Pushes++
		res.TotalFreq += c.Freq
	}
	for len(*h) > 1 {
		before := h.Snapshot()
		a := heap.Pop(h).(*HNode)
		b := heap.Pop(h).(*HNode)
		res.Pops += 2
		parent := &HNode{
			ID: nextID, Label: a.Label + b.Label, Freq: a.Freq + b.Freq,
			Left: a, Right: b,
		}
		nextID++
		heap.Push(h, parent)
		res.Pushes++
		res.Steps = append(res.Steps, HuffStep{
			Round: len(res.Steps) + 1, HeapBefore: before,
			A: brief(a), B: brief(b), Parent: brief(parent), HeapAfter: h.Snapshot(),
		})
	}
	res.Tree = (*h)[0]
	fillCodes(res.Tree, "", &res.Codes)
	sort.Slice(res.Codes, func(i, j int) bool { return res.Codes[i].Ch < res.Codes[j].Ch })
	for _, c := range res.Codes {
		res.WPL += c.Freq * c.Bits
	}
	n := len(chars)
	res.FixedEach = 0
	for 1<<res.FixedEach < n {
		res.FixedEach++
	}
	res.FixedBits = res.FixedEach * res.TotalFreq
	if res.FixedBits > 0 {
		res.SavedPct = float64(res.FixedBits-res.WPL) * 100.0 / float64(res.FixedBits)
	}
	return res
}

// HuffmanLinear 是「每轮线性扫描最小两项」的朴素版，只返回 WPL，供 benchmark 对照。
func HuffmanLinear(freqs []int) int {
	nodes := make([]int, len(freqs))
	copy(nodes, freqs)
	wpl := 0
	for len(nodes) > 1 {
		i1, i2 := -1, -1
		for i, v := range nodes {
			if i1 == -1 || v < nodes[i1] {
				i2, i1 = i1, i
			} else if i2 == -1 || v < nodes[i2] {
				i2 = i
			}
		}
		sum := nodes[i1] + nodes[i2]
		wpl += sum
		hi, lo := i1, i2
		if hi < lo {
			hi, lo = lo, hi
		}
		nodes = append(nodes[:lo], nodes[lo+1:]...)
		hi--
		nodes = append(nodes[:hi], nodes[hi+1:]...)
		nodes = append(nodes, sum)
	}
	return wpl
}

// HuffmanHeapWPL 是堆版只算 WPL 的入口，供 benchmark 公平对照。
func HuffmanHeapWPL(freqs []int) int {
	h := &NodeHeap{}
	heap.Init(h)
	for i, f := range freqs {
		heap.Push(h, &HNode{ID: i, Label: string(rune('a' + i%26)), Freq: f})
	}
	wpl := 0
	for len(*h) > 1 {
		a := heap.Pop(h).(*HNode)
		b := heap.Pop(h).(*HNode)
		sum := a.Freq + b.Freq
		wpl += sum
		heap.Push(h, &HNode{Freq: sum})
	}
	return wpl
}
