package ds09queue

import "testing"

var sinkInt int
var sinkBig Big

// Big = 16 个 int（128B），用来放大整段拷贝的代价。
type Big [16]int

// 稳态队列：保持 K 个元素，每次一进一出。
// naive 用 q=q[1:]+append；ring 用固定数组取模。
func benchNaiveSteady(b *testing.B, K int) {
	n := NewNaive(K * 2)
	for i := 0; i < K; i++ {
		n.Push(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		n.Pop()
		n.Push(i)
		sinkInt = n.q[len(n.q)-1]
	}
}

func benchRingSteady(b *testing.B, K int) {
	r := NewRing(K)
	for i := 0; i < K; i++ {
		r.Push(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v, _ := r.Pop()
		r.Push(i)
		sinkInt = v
	}
}

func BenchmarkNaiveSteady8(b *testing.B)    { benchNaiveSteady(b, 8) }
func BenchmarkRingSteady8(b *testing.B)     { benchRingSteady(b, 8) }
func BenchmarkNaiveSteady64(b *testing.B)   { benchNaiveSteady(b, 64) }
func BenchmarkRingSteady64(b *testing.B)    { benchRingSteady(b, 64) }
func BenchmarkNaiveSteady1024(b *testing.B) { benchNaiveSteady(b, 1024) }
func BenchmarkRingSteady1024(b *testing.B)  { benchRingSteady(b, 1024) }

// 纯出队对照：证明 q=q[1:] 出队本身是常数步、零分配。
func BenchmarkNaivePopOnly(b *testing.B) {
	n := NewNaive(b.N + 1)
	for i := 0; i < b.N; i++ {
		n.Push(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkInt = n.Pop()
	}
}

func BenchmarkRingPopOnly(b *testing.B) {
	r := NewRing(b.N + 1)
	for i := 0; i < b.N; i++ {
		r.Push(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkInt, _ = r.Pop()
	}
}

// 双端队列：头部插入。slice 头插要整段搬移，deque 头插只动指针。
// 稳态头插：保持 N 个元素，头部插一个再头部弹一个。
func BenchmarkSlicePushFront(b *testing.B) {
	const N = 1024
	s := make([]int, 0, N+1)
	for j := 0; j < N; j++ {
		s = append(s, j)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s = append(s, 0)
		copy(s[1:], s[:N])
		s[0] = -1
		sinkInt = s[0]
		s = s[:N]
	}
}

func BenchmarkDequePushFront(b *testing.B) {
	const N = 1024
	d := NewDeque(N + 2)
	for j := 0; j < N; j++ {
		d.PushBack(j)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		d.PushFront(-1)
		sinkInt, _ = d.PopFront()
	}
}

// 大元素（128B）稳态进出：放大整段拷贝的代价。
func benchNaiveSteadyBig(b *testing.B, K int) {
	n := make([]Big, 0, K*2)
	for i := 0; i < K; i++ {
		n = append(n, Big{0: i})
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		n = n[1:]
		n = append(n, Big{0: i})
		sinkBig = n[len(n)-1]
	}
}

func benchRingSteadyBig(b *testing.B, K int) {
	buf := make([]Big, K+1)
	head, tail := 0, 0
	for i := 0; i < K; i++ {
		buf[tail] = Big{0: i}
		tail = (tail + 1) % len(buf)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sinkBig = buf[head]
		head = (head + 1) % len(buf)
		buf[tail] = Big{0: i}
		tail = (tail + 1) % len(buf)
	}
}

func BenchmarkNaiveSteadyBig64(b *testing.B) { benchNaiveSteadyBig(b, 64) }
func BenchmarkRingSteadyBig64(b *testing.B)  { benchRingSteadyBig(b, 64) }
