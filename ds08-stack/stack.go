// Package ds08stack 对比数组栈与链式栈，并给出逃逸分析的可核验样本。
package ds08stack

// ArrayStack 是建立在切片上的数组栈：push/pop 只动末尾，容量足够时零分配。
type ArrayStack[T any] struct {
	data []T
}

// NewArrayStack 预分配 cap 个槽位，避免扩容干扰基准测试。
func NewArrayStack[T any](cap int) *ArrayStack[T] {
	return &ArrayStack[T]{data: make([]T, 0, cap)}
}

func (s *ArrayStack[T]) Push(v T) { s.data = append(s.data, v) }

func (s *ArrayStack[T]) Pop() (T, bool) {
	if len(s.data) == 0 {
		var zero T
		return zero, false
	}
	v := s.data[len(s.data)-1]
	var zero T
	s.data[len(s.data)-1] = zero // 让引用类型元素可被回收
	s.data = s.data[:len(s.data)-1]
	return v, true
}

func (s *ArrayStack[T]) Len() int { return len(s.data) }

// linkedNode 是链式栈节点。
type linkedNode[T any] struct {
	v    T
	next *linkedNode[T]
}

// LinkedStack 每次 push 分配一个节点；不需要预分配容量。
type LinkedStack[T any] struct {
	top *linkedNode[T]
	n   int
}

func (s *LinkedStack[T]) Push(v T) {
	s.top = &linkedNode[T]{v: v, next: s.top}
	s.n++
}

func (s *LinkedStack[T]) Pop() (T, bool) {
	if s.top == nil {
		var zero T
		return zero, false
	}
	v := s.top.v
	s.top = s.top.next
	s.n--
	return v, true
}

func (s *LinkedStack[T]) Len() int { return s.n }
