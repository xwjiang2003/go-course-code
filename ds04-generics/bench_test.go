package ds04generics

import (
	"fmt"
	"testing"
)

// 讲稿里统一用 n=1000 的 push/pop 往返；-count=5 -benchtime=200ms 记录到 bench_raw.txt。
const benchN = 1000

// Big 是大整数：超过 256 的 int 装箱必须走堆分配，不能命中 runtime 的静态小整数表。
const BoxedValue = 10000

// Sink 必须和被测元素同类型。如果写成 any，泛型版也会被自己的 Sink 装箱，
// 得出「泛型也 1000 allocs」的假结论 —— 这是第一版 benchmark 踩过的坑。
var (
	SinkInt    int
	SinkPair   Pair
	SinkString string
)

var preStrings = func() []string {
	x := make([]string, benchN)
	for i := range x {
		x[i] = fmt.Sprintf("k%d", i)
	}
	return x
}()

func BenchmarkGenericInt(b *testing.B) {
	b.ReportAllocs()
	s := NewStack[int](benchN)
	for i := 0; i < b.N; i++ {
		for j := 0; j < benchN; j++ {
			s.Push(BoxedValue + j)
		}
		for j := 0; j < benchN; j++ {
			v, _ := s.Pop()
			SinkInt = v
		}
	}
}

func BenchmarkAnyInt(b *testing.B) {
	b.ReportAllocs()
	s := NewAnyStack(benchN)
	for i := 0; i < b.N; i++ {
		for j := 0; j < benchN; j++ {
			s.Push(BoxedValue + j) // 这里装箱
		}
		for j := 0; j < benchN; j++ {
			v, _ := s.Pop()
			SinkInt = v.(int) // 这里断言
		}
	}
}

func BenchmarkGenericPair(b *testing.B) {
	b.ReportAllocs()
	s := NewStack[Pair](benchN)
	for i := 0; i < b.N; i++ {
		for j := 0; j < benchN; j++ {
			s.Push(Pair{A: int64(BoxedValue + j), B: int64(j)})
		}
		for j := 0; j < benchN; j++ {
			v, _ := s.Pop()
			SinkPair = v
		}
	}
}

func BenchmarkAnyPair(b *testing.B) {
	b.ReportAllocs()
	s := NewAnyStack(benchN)
	for i := 0; i < b.N; i++ {
		for j := 0; j < benchN; j++ {
			s.Push(Pair{A: int64(BoxedValue + j), B: int64(j)})
		}
		for j := 0; j < benchN; j++ {
			v, _ := s.Pop()
			SinkPair = v.(Pair)
		}
	}
}

// 字符串预先构造好，避免把 fmt.Sprintf 的成本算进栈操作。
func BenchmarkGenericString(b *testing.B) {
	b.ReportAllocs()
	s := NewStack[string](benchN)
	for i := 0; i < b.N; i++ {
		for j := 0; j < benchN; j++ {
			s.Push(preStrings[j])
		}
		for j := 0; j < benchN; j++ {
			v, _ := s.Pop()
			SinkString = v
		}
	}
}

func BenchmarkAnyString(b *testing.B) {
	b.ReportAllocs()
	s := NewAnyStack(benchN)
	for i := 0; i < b.N; i++ {
		for j := 0; j < benchN; j++ {
			s.Push(preStrings[j])
		}
		for j := 0; j < benchN; j++ {
			v, _ := s.Pop()
			SinkString = v.(string)
		}
	}
}
