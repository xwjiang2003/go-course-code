package ds06append

import "testing"

// 预分配 vs 不预分配：追加 1000 / 10000 个元素。
func BenchmarkNoPrealloc1000(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		var s []int
		for j := 0; j < 1000; j++ {
			s = append(s, j)
		}
		Sink = len(s)
	}
}

func BenchmarkPrealloc1000(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		s := make([]int, 0, 1000)
		for j := 0; j < 1000; j++ {
			s = append(s, j)
		}
		Sink = len(s)
	}
}

func BenchmarkNoPrealloc10000(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		var s []int
		for j := 0; j < 10000; j++ {
			s = append(s, j)
		}
		Sink = len(s)
	}
}

func BenchmarkPrealloc10000(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		s := make([]int, 0, 10000)
		for j := 0; j < 10000; j++ {
			s = append(s, j)
		}
		Sink = len(s)
	}
}

// 单次 append 多元素 vs 逐个 append：验证判定门①。
func BenchmarkAppendBatch(b *testing.B) {
	b.ReportAllocs()
	more := make([]int, 1000)
	for i := 0; i < b.N; i++ {
		s := make([]int, 0, 8)
		s = append(s, more...)
		Sink = len(s)
	}
}

func BenchmarkAppendLoop(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		s := make([]int, 0, 8)
		for j := 0; j < 1000; j++ {
			s = append(s, j)
		}
		Sink = len(s)
	}
}

var Sink int
