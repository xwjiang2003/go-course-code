package main

import (
	"fmt"

	"ds15-tree"
)

func main() {
	root := tree.BuildSampleTree()

	fmt.Println("=== 7 节点完全二叉树：四种遍历序列与栈深 ===")
	pre, preD := tree.PreorderRecursive(root)
	in, inD := tree.InorderRecursive(root)
	post, postD := tree.PostorderRecursive(root)
	fmt.Printf("前序 递归 = %v 栈深=%d\n", pre, preD)
	fmt.Printf("中序 递归 = %v 栈深=%d\n", in, inD)
	fmt.Printf("后序 递归 = %v 栈深=%d\n", post, postD)

	preI, preP := tree.PreorderIterative(root)
	inI, inP := tree.InorderIterative(root)
	postI, postP := tree.PostorderIterative(root)
	fmt.Printf("前序 迭代 = %v 显式栈峰值=%d\n", preI, preP)
	fmt.Printf("中序 迭代 = %v 显式栈峰值=%d\n", inI, inP)
	fmt.Printf("后序 迭代 = %v 显式栈峰值=%d\n", postI, postP)

	levels, qPeak := tree.LevelOrder(root)
	fmt.Printf("层序 BFS = %v 分层=%v 队列峰值=%d\n",
		tree.FlattenLevels(levels), levels, qPeak)

	fmt.Println("=== 1024 层左斜链：栈深反转 ===")
	chain := tree.BuildSkewChain(1024)
	_, chainD := tree.PreorderRecursive(chain)
	_, chainP := tree.PreorderIterative(chain)
	fmt.Printf("递归前序 最大递归深度=%d\n", chainD)
	fmt.Printf("迭代前序 显式栈峰值=%d\n", chainP)

	fmt.Println("=== 栈回溯文本字节数（runtime.Stack，递归最深处抓取）===")
	for _, d := range []int{10, 100, 1000} {
		fmt.Printf("深度 %-5d 回溯字节=%d\n", d, tree.StackTraceBytes(d))
	}
}
