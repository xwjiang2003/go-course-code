package ds03

import (
	"fmt"
	"testing"
)

// 第 03 集《复杂度分析：benchmark 实测，不空谈大 O》配套 benchmark
// Go 1.25.14 / Intel Core Ultra 5 338H
// 跑法：go test -bench=. -benchmem -count=5 -benchtime=200ms
//
// 两组对照：
//   BenchmarkLinear    —— O(n)：n 次 map 查找，每步常数大（约 10ns/次）
//   BenchmarkQuadratic —— O(n²)：n² 次整数加法，每步常数极小（亚纳秒/次）
// 小 n 时 O(n²) 反而更快，交叉点由 bench_raw.txt 实测给出，不靠猜。

var sizes = []int{1, 2, 4, 8, 16, 32, 64, 128, 256, 512, 1024, 2048}

var probeMap = map[int]int{
	0: 0, 1: 1, 2: 2, 3: 3, 4: 4, 5: 5, 6: 6, 7: 7,
	8: 8, 9: 9, 10: 10, 11: 11, 12: 12, 13: 13, 14: 14, 15: 15,
}

// linearMap 做 n 次 map 查找，复杂度 O(n)。
func linearMap(n int) int64 {
	var s int64
	for i := 0; i < n; i++ {
		s += int64(probeMap[i&15])
	}
	return s
}

// quadraticAdd 做 n² 次整数加法，复杂度 O(n²)。
func quadraticAdd(n int) int64 {
	var s int64
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			s += int64(j)
		}
	}
	return s
}

func BenchmarkLinear(b *testing.B) {
	for _, n := range sizes {
		n := n
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				Sink = linearMap(n)
			}
		})
	}
}

func BenchmarkQuadratic(b *testing.B) {
	for _, n := range sizes {
		n := n
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				Sink = quadraticAdd(n)
			}
		})
	}
}

// ---- 结果必须"活着"：三种写法对照 ----
func BenchmarkKeepAlive(b *testing.B) {
	b.Run("discarded", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			SumDiscarded(1024)
		}
	})
	b.Run("sink", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			SumToSink(1024)
		}
	})
	b.Run("runtime.KeepAlive", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			SumKeepAlive(1024)
		}
	})
}
