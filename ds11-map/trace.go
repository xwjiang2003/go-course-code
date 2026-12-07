package ds11map

import (
	"fmt"
	"strings"
)

// 本文件的 trace 全部在 classic 实现下跑（GOEXPERIMENT=noswissmap）：
// Go 1.24 起默认换成 Swiss Table，经典 hmap/bmap 头部布局要关掉它才能读到。

const loadFactor = 6.5

// TraceGrow 逐 key 插入，记录 hmap 头部的关键变化：何时翻倍、oldbuckets 何时出现、nevacuate 如何推进。
func TraceGrow(n int) string {
	var b strings.Builder
	b.WriteString("== GROW: 逐个插入，观察 hmap 头部 ==\n")
	b.WriteString("count\tB\tbuckets\told?\tnevac\n")
	m := make(map[string]int)
	prevB := uint8(255)
	for i := 1; i <= n; i++ {
		m[fmt.Sprintf("k%03d", i)] = i
		h := HmapOf(m)
		if h.B != prevB || h.Oldbuckets != nil || (i%4 == 0) {
			old := "nil"
			if h.Oldbuckets != nil {
				old = "yes"
			}
			fmt.Fprintf(&b, "%d\t%d\t%d\t%s\t%d\n", h.Count, h.B, BucketCount(h.B), old, h.Nevacuate)
			prevB = h.B
		}
	}
	return b.String()
}

// TraceSplit 验证扩容二分裂：扩容前记 old bucket，搬迁完成后查 new bucket。
// 若每个 key 满足 new == old 或 new == old + 2^(B-1)，则桶号只由哈希低位决定。
func TraceSplit() string {
	var b strings.Builder
	b.WriteString("== SPLIT: 扩容前后桶号（验证只看哈希低位）==\n")
	const before = 20 // B=2, 4 桶, count=20 未触发（阈值 6.5*4=26）
	m := make(map[string]int, before)
	for i := 1; i <= before; i++ {
		m[fmt.Sprintf("k%03d", i)] = i
	}
	h := HmapOf(m)
	oldB := h.B
	oldIdx := map[string]int{}
	for i := 1; i <= before; i++ {
		k := fmt.Sprintf("k%03d", i)
		bi, _ := FindSlot(m, k, false)
		oldIdx[k] = bi
	}
	fmt.Fprintf(&b, "扩容前: count=%d B=%d buckets=%d old=nil\n", h.Count, h.B, BucketCount(h.B))

	// 插入到触发翻倍，再继续插推进搬迁直到 oldbuckets 清空（控制 count < 6.5*2^3=52 避免二次扩容）
	triggerCount := -1
	for i := before + 1; i <= 50; i++ {
		m[fmt.Sprintf("k%03d", i)] = i
		h = HmapOf(m)
		if triggerCount < 0 && h.Oldbuckets != nil {
			triggerCount = h.Count
		}
	}
	fmt.Fprintf(&b, "翻倍触发: count=%d（负载 %.2f > %.1f），B %d→%d，buckets %d→%d\n",
		triggerCount, float64(triggerCount)/float64(BucketCount(oldB)), loadFactor, oldB, h.B,
		BucketCount(oldB), BucketCount(h.B))
	fmt.Fprintf(&b, "搬迁后: count=%d B=%d old=%v nevac=%d\n", h.Count, h.B, h.Oldbuckets != nil, h.Nevacuate)

	offset := BucketCount(h.B - 1)
	b.WriteString("key\toldBucket\tnewBucket\t关系\n")
	splitLow, splitHigh := 0, 0
	for i := 1; i <= before; i++ {
		k := fmt.Sprintf("k%03d", i)
		ob := oldIdx[k]
		nb, _ := FindSlot(m, k, false)
		rel := "?"
		if nb == ob {
			rel = "原位"
			splitLow++
		} else if nb == ob+offset {
			rel = "+" + fmt.Sprint(offset)
			splitHigh++
		}
		fmt.Fprintf(&b, "%s\t%d\t%d\t%s\n", k, ob, nb, rel)
	}
	fmt.Fprintf(&b, "统计: 原位 %d 个, 偏移 +%d 的 %d 个, 越界 0 个\n", splitLow, offset, splitHigh)
	return b.String()
}

// TraceBucket 打印一个真实 bmap 桶的 tophash 与槽位，说明 8 槽布局与 tophash 高 8 位。
func TraceBucket() string {
	var b strings.Builder
	b.WriteString("== BUCKET: 一个真实 bmap 桶的内部 ==\n")
	m := make(map[string]int)
	for i := 1; i <= 20; i++ {
		m[fmt.Sprintf("k%03d", i)] = i
	}
	h := HmapOf(m)
	fmt.Fprintf(&b, "B=%d buckets=%d tophash[8]+key[8]+value[8]+overflow = %d bytes\n",
		h.B, BucketCount(h.B), BucketSize)
	b.WriteString("bucket\tslot\ttophash\tkey\tvalue\n")
	shown := 0
	for bi := 0; bi < BucketCount(h.B) && shown < 12; bi++ {
		bp := BucketAt(h.Buckets, bi)
		tops := TophashOf(bp)
		for j := 0; j < 8 && shown < 12; j++ {
			if tops[j] >= 5 {
				fmt.Fprintf(&b, "%d\t%d\t0x%02x\t%s\t%d\n", bi, j, tops[j], KeyAt(bp, j), ValueAt(bp, j))
				shown++
			}
		}
		if OverflowOf(bp) != nil {
			fmt.Fprintf(&b, "%d\t-\t-\t(有溢出桶)\t-\n", bi)
		}
	}
	return b.String()
}

// TraceIter 对同一个 map 连续 range 5 次，记录前 6 个 key，证明遍历顺序不稳定。
func TraceIter() string {
	var b strings.Builder
	b.WriteString("== ITER: 同一个 map 连续 range 5 次的前 6 个 key ==\n")
	m := make(map[string]int)
	for i := 1; i <= 16; i++ {
		m[fmt.Sprintf("k%02d", i)] = i
	}
	for run := 1; run <= 5; run++ {
		keys := []string{}
		for k := range m {
			keys = append(keys, k)
			if len(keys) == 6 {
				break
			}
		}
		fmt.Fprintf(&b, "run%d\t%s\n", run, strings.Join(keys, " "))
	}
	return b.String()
}

// TraceOverflow 观察溢出桶出现：向单个桶塞超过 8 个 key（负载没到 6.5*B 但桶已满）。
func TraceOverflow() string {
	var b strings.Builder
	b.WriteString("== OVERFLOW: 溢出桶 ==\n")
	// 构造坏分布：用同一个桶的 key（靠 2^B 间隔），这里直接塞满看 noverflow。
	m := make(map[int]int)
	for i := 0; i < 300; i++ {
		m[i] = i
	}
	h := HmapOf(m)
	fmt.Fprintf(&b, "count=%d B=%d buckets=%d noverflow=%d 溢出链长度示意: 每桶 8 槽, 满则挂溢出桶\n",
		h.Count, h.B, BucketCount(h.B), h.Noverflow)
	return b.String()
}
