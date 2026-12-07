package ds11map

import (
	"fmt"
	"testing"
)

// BenchmarkMapGrow 测「不预分配 vs 预分配」的写入耗时，解释扩容搬迁的真实代价。
func BenchmarkMapGrow(b *testing.B) {
	for _, n := range []int{16, 128, 1024} {
		b.Run(fmt.Sprintf("NoHint_%d", n), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				m := make(map[int]int)
				for j := 0; j < n; j++ {
					m[j] = j
				}
			}
		})
		b.Run(fmt.Sprintf("Hint_%d", n), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				m := make(map[int]int, n)
				for j := 0; j < n; j++ {
					m[j] = j
				}
			}
		})
	}
}
