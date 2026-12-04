package ds08stack

// 本文件是 -gcflags='-m -m' 的观测样本。每个函数旁边标注预期结论，
// 真值以 escape_raw.txt 里编译器输出为准，由 verify_test.go 断言。

// NoEscapeValue：值传递，局部变量留在栈上。
func NoEscapeValue(n int) int {
	x := n * 2
	return x + 1
}

// EscapeReturnPtr：返回局部变量的地址 —— 必须搬到堆上。
func EscapeReturnPtr() *int {
	x := 42
	return &x
}

// NoEscapeArray：局部小数组只读取值，留在栈上。
func NoEscapeArray() int {
	var a [4]int
	a[0] = 7
	return a[0]
}

// EscapeClosure：闭包捕获并回传，捕获变量搬到堆上。
func EscapeClosure() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}

// EscapeIface：装箱进接口后返回，值搬到堆上。
func EscapeIface(v int) any {
	return v
}

// EscapeSlice：返回局部切片，底层数组搬到堆上。
func EscapeSlice() []int {
	s := make([]int, 4)
	s[0] = 9
	return s
}

// Sample 是一组用于逃逸/留栈对照的结构体。
type Sample struct {
	A int
	B int
}

// NoEscapeStructOnly：只读取局部结构体字段，留栈。
func NoEscapeStructOnly(n int) int {
	var s Sample
	s.A = n
	return s.B + s.A
}

// EscapeStructPtr：返回局部结构体指针，搬堆。
func EscapeStructPtr(n int) *Sample {
	s := &Sample{A: n}
	return s
}
