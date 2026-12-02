// Package ds04generics 是第 04 集「泛型容器抽象」的讲稿代码。
// 同一个栈写两遍：泛型版在编译期确定元素类型，any 版在运行期装箱。
package ds04generics

// Pair 是讲稿里用来代表「业务结构体」的元素类型。
type Pair struct {
	A int64
	B int64
}

// Stack 是泛型栈：T 在编译期单态化，data 里直接放 T，不放接口头。
type Stack[T any] struct {
	data []T
}

// NewStack 建一个预分配容量的泛型栈。
func NewStack[T any](cap int) *Stack[T] {
	return &Stack[T]{data: make([]T, 0, cap)}
}

// Push 压栈。值以 T 的原样写入切片，没有装箱。
func (s *Stack[T]) Push(v T) {
	s.data = append(s.data, v)
}

// Pop 出栈。空栈返回 T 的零值和 false。
func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	n := len(s.data)
	if n == 0 {
		return zero, false
	}
	v := s.data[n-1]
	s.data[n-1] = zero // 切掉引用，避免大对象被栈底层数组拴住
	s.data = s.data[:n-1]
	return v, true
}

// Len 返回当前元素个数。
func (s *Stack[T]) Len() int { return len(s.data) }

// AnyStack 是 interface{}（any）版栈：每个元素都装进 (type, data) 两词接口。
type AnyStack struct {
	data []any
}

// NewAnyStack 建一个预分配容量的 any 栈。
func NewAnyStack(cap int) *AnyStack {
	return &AnyStack{data: make([]any, 0, cap)}
}

// Push 压栈。v 在这里被装箱：小整数走静态表，大整数/结构体要堆分配。
func (s *AnyStack) Push(v any) {
	s.data = append(s.data, v)
}

// Pop 出栈，返回的是接口，调用方还要做类型断言才能拿到具体类型。
func (s *AnyStack) Pop() (any, bool) {
	n := len(s.data)
	if n == 0 {
		return nil, false
	}
	v := s.data[n-1]
	s.data[n-1] = nil
	s.data = s.data[:n-1]
	return v, true
}

// Len 返回当前元素个数。
func (s *AnyStack) Len() int { return len(s.data) }
