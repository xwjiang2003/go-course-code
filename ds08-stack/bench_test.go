package ds08stack

import "testing"

const stackN = 4096

var sinkInt int
var sinkPtr *int
var sinkSample *Sample

// ---- 数组栈 vs 链式栈：同样压入/弹出 stackN 次 ----

func BenchmarkPushPopArray(b *testing.B) {
	s := NewArrayStack[int](stackN)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for j := 0; j < stackN; j++ {
			s.Push(j)
		}
		for j := 0; j < stackN; j++ {
			v, _ := s.Pop()
			sinkInt = v
		}
	}
}

func BenchmarkPushPopLinked(b *testing.B) {
	s := &LinkedStack[int]{}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for j := 0; j < stackN; j++ {
			s.Push(j)
		}
		for j := 0; j < stackN; j++ {
			v, _ := s.Pop()
			sinkInt = v
		}
	}
}

// ---- 留栈 vs 逃逸：同一个局部变量，两种命运 ----

func BenchmarkValueNoEscape(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sinkInt = NoEscapeValue(i)
	}
}

func BenchmarkValueEscapes(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sinkPtr = EscapeReturnPtr()
	}
}

func BenchmarkStructNoEscape(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sinkInt = NoEscapeStructOnly(i)
	}
}

func BenchmarkStructEscapes(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sinkSample = EscapeStructPtr(i)
	}
}

// ---- 递归深度：栈帧增长的成本 ----

func recurse(n int, depth int) int {
	if n == 0 {
		return depth
	}
	var pad [16]int
	pad[0] = n
	return recurse(n-1, depth+1) + pad[0]&0
}

func BenchmarkRecurse8(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sinkInt = recurse(8, 0)
	}
}

func BenchmarkRecurse64(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sinkInt = recurse(64, 0)
	}
}

func BenchmarkRecurse256(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sinkInt = recurse(256, 0)
	}
}
