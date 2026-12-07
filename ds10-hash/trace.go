package ds10hash

import (
	"fmt"
	"strings"
)

// demoKeys 是讲稿里固定的 12 个 key，保证每次落桶分布可复现。
var demoKeys = []string{
	"go", "map", "key", "val", "cap", "len",
	"ptr", "buf", "hash", "slot", "load", "seed",
}

// TraceLanding 输出 12 个 key 落进 12 个桶的分布，标出哪些桶发生碰撞。
// 每行格式：key=xx hash=xxxxxxxx bucket=n collide=yes/no
func TraceLanding(nbucket int) string {
	c := NewChained(nbucket, fnv1a)
	var b strings.Builder
	first := map[int]string{}
	for _, k := range demoKeys {
		i := c.idx(k)
		collide := false
		if occupant, ok := first[i]; ok {
			collide = true
			fmt.Fprintf(&b, "  ↳ %s 撞进 bucket %d，已 occupant=%s\n", k, i, occupant)
		} else {
			first[i] = k
		}
		fmt.Fprintf(&b, "key=%-5s hash=%08x bucket=%2d collide=%v\n", k, fnv1a(k), i, collide)
		c.Put(k, 1)
	}
	return b.String()
}

// TraceCollide 用固定 key 池跑生日悖论：n 个 key 落进 B 个桶，统计至少一次碰撞的比例。
// 为可复现，用 fnv1a 对 "k0".."k(N-1)" 取模，逐 n 输出。
func TraceCollide(nbucket int) string {
	var b strings.Builder
	for _, n := range []int{2, 4, 8, 12, 16, 20, 24} {
		used := make(map[int]bool)
		hits := 0
		for i := 0; i < n; i++ {
			h := fnv1a(fmt.Sprintf("k%d", i)) % uint32(nbucket)
			if used[int(h)] {
				hits++
			}
			used[int(h)] = true
		}
		fmt.Fprintf(&b, "keys=%2d buckets=%d collisions=%d\n", n, nbucket, hits)
	}
	return b.String()
}

// TraceBadHash 对比好哈希与坏哈希在 12 个 key / 12 桶下的落桶数。
func TraceBadHash() string {
	var b strings.Builder
	for _, hf := range []struct {
		name string
		fn   func(string) uint32
	}{{"fnv1a", fnv1a}, {"badHash(长度)", badHash}} {
		c := NewChained(12, hf.fn)
		used := map[int]int{}
		for _, k := range demoKeys {
			used[c.idx(k)]++
			c.Put(k, 1)
		}
		max := 0
		occupied := 0
		for _, v := range used {
			if v > max {
				max = v
			}
			if v > 0 {
				occupied++
			}
		}
		fmt.Fprintf(&b, "hash=%-18s occupied_buckets=%2d/12 max_chain=%d\n", hf.name, occupied, max)
	}
	return b.String()
}

// TraceProbing 在负载因子 0.5 / 0.75 / 1.0 下，测两种解法的平均比较/探测次数。
func TraceProbing() string {
	var b strings.Builder
	for _, lf := range []float64{0.5, 0.75, 1.0} {
		const B = 32
		n := int(float64(B) * lf)
		c := NewChained(B, fnv1a)
		o := NewOpenAddr(B, fnv1a)
		keys := make([]string, 0, n)
		for i := 0; i < n; i++ {
			k := fmt.Sprintf("k%d", i)
			keys = append(keys, k)
			c.Put(k, i)
			o.Put(k, i)
		}
		chainCmp, openCmp := 0, 0
		for i, k := range keys {
			_, _, cc := c.Get(k)
			_, _, oc := o.Get(k)
			chainCmp += cc
			openCmp += oc
			_ = i
		}
		fmt.Fprintf(&b, "load=%.2f keys=%2d chain_avg_cmp=%.3f open_avg_probe=%.3f\n",
			lf, n, float64(chainCmp)/float64(n), float64(openCmp)/float64(n))
	}
	return b.String()
}

// TraceAll 汇总全部 trace，供 verify_test.go 与 cmd/trace 使用。
func TraceAll() string {
	var b strings.Builder
	b.WriteString("== landing ==\n")
	b.WriteString(TraceLanding(12))
	b.WriteString("== birthday ==\n")
	b.WriteString(TraceCollide(12))
	b.WriteString("== badhash ==\n")
	b.WriteString(TraceBadHash())
	b.WriteString("== probing ==\n")
	b.WriteString(TraceProbing())
	return b.String()
}
