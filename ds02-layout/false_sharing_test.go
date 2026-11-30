package ds02

import (
	"sync"
	"testing"
)

// 第 02 集《内存布局与伪共享》配套 benchmark
// Go 1.25.14 / Intel Core Ultra 5 338H
// 跑法：go test -bench=. -benchmem -cpu=1,2,4 -count=5 -benchtime=200ms
//
// 关键：-cpu=1 与 -cpu=2 对比。伪共享只在多核真并行时发生。

const iterations = 1_000_000

// tight：两个计数器相邻，同属一条 64 字节 cache line。
type tightCounter struct {
	a int64
	b int64
}

// padded：中间隔 7 个 int64（56 字节），把 b 推到下一条 cache line。
type paddedCounter struct {
	a int64
	_ [7]int64
	b int64
}

// 两个 goroutine 同时起跑，各写各的字段；用 channel 保证同时开始。
func twoWriters(writeA, writeB func()) {
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); <-start; writeA() }()
	go func() { defer wg.Done(); <-start; writeB() }()
	close(start)
	wg.Wait()
}

// ---- 对照组：单 goroutine 顺序写，不受 GOMAXPROCS 影响 ----

func BenchmarkTightSequential(b *testing.B) {
	for i := 0; i < b.N; i++ {
		var c tightCounter
		for j := 0; j < iterations; j++ {
			c.a++
		}
		for j := 0; j < iterations; j++ {
			c.b++
		}
	}
}

func BenchmarkPaddedSequential(b *testing.B) {
	for i := 0; i < b.N; i++ {
		var c paddedCounter
		for j := 0; j < iterations; j++ {
			c.a++
		}
		for j := 0; j < iterations; j++ {
			c.b++
		}
	}
}

// ---- 实验组：两个 goroutine 并行写 ----

func BenchmarkTightParallel(b *testing.B) {
	for i := 0; i < b.N; i++ {
		var c tightCounter
		twoWriters(
			func() {
				for j := 0; j < iterations; j++ {
					c.a++
				}
			},
			func() {
				for j := 0; j < iterations; j++ {
					c.b++
				}
			},
		)
	}
}

func BenchmarkPaddedParallel(b *testing.B) {
	for i := 0; i < b.N; i++ {
		var c paddedCounter
		twoWriters(
			func() {
				for j := 0; j < iterations; j++ {
					c.a++
				}
			},
			func() {
				for j := 0; j < iterations; j++ {
					c.b++
				}
			},
		)
	}
}
