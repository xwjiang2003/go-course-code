// cmd/bloom 实测布隆过滤器误判率并与理论公式对照，验证「有假阳性无假阴性」与参数选择。
package main

import (
	"fmt"
	"hash/fnv"
	"math"
)

type bloom struct {
	bits []uint64
	m    uint64 // bit 数
	k    uint64 // 哈希函数个数
}

func newBloom(m, k uint64) *bloom {
	return &bloom{bits: make([]uint64, (m+63)/64), m: m, k: k}
}

// hashPair 生成两个独立 64 位哈希，其余 k 个用 Kirsch-Mitzenmacher 组合 h_i = h1 + i*h2。
func hashPair(s string) (uint64, uint64) {
	h := fnv.New64a()
	_, _ = h.Write([]byte(s))
	h1 := h.Sum64()
	h2hash := fnv.New64()
	_, _ = h2hash.Write([]byte(s))
	h2 := h2hash.Sum64() | 1 // 保证奇数，避免与 m 的 2 的幂同周期
	return h1, h2
}

func (b *bloom) add(s string) {
	h1, h2 := hashPair(s)
	for i := uint64(0); i < b.k; i++ {
		pos := (h1 + i*h2) % b.m
		b.bits[pos/64] |= 1 << (pos % 64)
	}
}

func (b *bloom) mightContain(s string) bool {
	h1, h2 := hashPair(s)
	for i := uint64(0); i < b.k; i++ {
		pos := (h1 + i*h2) % b.m
		if b.bits[pos/64]&(1<<(pos%64)) == 0 {
			return false
		}
	}
	return true
}

func theory(m, n, k float64) float64 {
	return math.Pow(1-math.Exp(-k*n/m), k)
}

func main() {
	fmt.Println("=== 布隆过滤器误判率实测 vs 理论公式 ===")
	fmt.Println("m(bit)\tn(插入数)\tk\t理论误判率\t实测误判率\t假阴性数")
	cases := []struct{ m, n, k uint64 }{
		{1 << 23, 500_000, 7},
		{1 << 24, 1_000_000, 7},
		{1 << 24, 2_000_000, 7},
	}
	for _, c := range cases {
		b := newBloom(c.m, c.k)
		// 插入 n 个已存在的键
		inserted := make([]string, 0, c.n)
		for i := uint64(0); i < c.n; i++ {
			s := fmt.Sprintf("present:%d", i)
			b.add(s)
			inserted = append(inserted, s)
		}
		// 检查已插入的键是否都在（假阴性必须为 0）
		falseNeg := 0
		for _, s := range inserted {
			if !b.mightContain(s) {
				falseNeg++
			}
		}
		// 查询 n 个不存在的键，统计假阳性
		falsePos := 0
		for i := uint64(0); i < c.n; i++ {
			if b.mightContain(fmt.Sprintf("absent:%d", i)) {
				falsePos++
			}
		}
		theoryRate := theory(float64(c.m), float64(c.n), float64(c.k))
		actualRate := float64(falsePos) / float64(c.n)
		fmt.Printf("%d\t%d\t%d\t%.4f\t%.4f\t%d\n",
			c.m, c.n, c.k, theoryRate, actualRate, falseNeg)
	}

	// 参数反推演示：给定 n 与目标误判率 p，m = -n*ln(p)/(ln2)^2，k = (m/n)*ln2
	fmt.Println("=== 参数反推（n=1e9, p=0.01）===")
	var n, p float64 = 1e9, 0.01
	m := -n * math.Log(p) / math.Pow(math.Ln2, 2)
	k := (m / n) * math.Ln2
	fmt.Printf("m=%.0f bit = %.2f MB, k=%.1f≈%d\n", m, m/8/1e6, k, uint64(math.Round(k)))
}
