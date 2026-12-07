package ds10hash

import (
	"fmt"
	"testing"
)

var sinkInt int
var sinkBool bool

func benchKeys(n int) []string {
	ks := make([]string, n)
	for i := range ks {
		ks[i] = fmt.Sprintf("k%d", i)
	}
	return ks
}

// 查找命中：不同负载因子下，拉链法 vs 线性探测。
func benchGetHit(b *testing.B, load float64, chained bool) {
	const B = 1024
	n := int(float64(B) * load)
	keys := benchKeys(n)
	if chained {
		c := NewChained(B, fnv1a)
		for i, k := range keys {
			c.Put(k, i)
		}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sinkInt, sinkBool, _ = c.Get(keys[i%n])
		}
	} else {
		o := NewOpenAddr(B, fnv1a)
		for i, k := range keys {
			o.Put(k, i)
		}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sinkInt, sinkBool, _ = o.Get(keys[i%n])
		}
	}
}

func BenchmarkChainGetHit50(b *testing.B) { benchGetHit(b, 0.5, true) }
func BenchmarkOpenGetHit50(b *testing.B)  { benchGetHit(b, 0.5, false) }
func BenchmarkChainGetHit75(b *testing.B) { benchGetHit(b, 0.75, true) }
func BenchmarkOpenGetHit75(b *testing.B)  { benchGetHit(b, 0.75, false) }
func BenchmarkChainGetHit90(b *testing.B) { benchGetHit(b, 0.9, true) }
func BenchmarkOpenGetHit90(b *testing.B)  { benchGetHit(b, 0.9, false) }

// 坏哈希退化：好哈希 vs 坏哈希，查同样 12 个 key。
func benchBadHash(b *testing.B, hash func(string) uint32) {
	const B = 16
	c := NewChained(B, hash)
	for i, k := range demoKeys {
		c.Put(k, i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkInt, sinkBool, _ = c.Get(demoKeys[i%len(demoKeys)])
	}
}

func BenchmarkGoodHashGet(b *testing.B) { benchBadHash(b, fnv1a) }
func BenchmarkBadHashGet(b *testing.B)  { benchBadHash(b, badHash) }
