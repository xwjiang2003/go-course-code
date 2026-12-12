package tree

import "testing"

var benchSink []int

// 纯递归前序（无深度观测，用于公平 benchmark）。
func prePure(node *Node, out []int) []int {
	if node == nil {
		return out
	}
	out = append(out, node.Val)
	out = prePure(node.Left, out)
	out = prePure(node.Right, out)
	return out
}

// 纯迭代前序（无峰值观测，切片显式栈）。
func preIterPure(root *Node, out []int) []int {
	if root == nil {
		return out
	}
	st := []*Node{root}
	for len(st) > 0 {
		n := st[len(st)-1]
		st = st[:len(st)-1]
		out = append(out, n.Val)
		if n.Right != nil {
			st = append(st, n.Right)
		}
		if n.Left != nil {
			st = append(st, n.Left)
		}
	}
	return out
}

func BenchmarkPreorderRecursive(b *testing.B) {
	root := BuildSampleTree()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchSink = prePure(root, make([]int, 0, 8))
	}
}

func BenchmarkPreorderIterative(b *testing.B) {
	root := BuildSampleTree()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchSink = preIterPure(root, make([]int, 0, 8))
	}
}

// BenchmarkSkewRecursive / BenchmarkSkewIterative：1024 层斜链上的对照。
func BenchmarkSkewRecursive(b *testing.B) {
	root := BuildSkewChain(1024)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchSink = prePure(root, make([]int, 0, 1024))
	}
}

func BenchmarkSkewIterative(b *testing.B) {
	root := BuildSkewChain(1024)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchSink = preIterPure(root, make([]int, 0, 1024))
	}
}
