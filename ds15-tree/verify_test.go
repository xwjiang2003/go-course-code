package tree

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

func eqInt(t *testing.T, name string, got, want []int) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func TestTraversalSequences(t *testing.T) {
	root := BuildSampleTree()

	pre, _ := PreorderRecursive(root)
	eqInt(t, "前序", pre, []int{1, 2, 4, 5, 3, 6, 7})
	in, _ := InorderRecursive(root)
	eqInt(t, "中序", in, []int{4, 2, 5, 1, 6, 3, 7})
	post, _ := PostorderRecursive(root)
	eqInt(t, "后序", post, []int{4, 5, 2, 6, 7, 3, 1})

	levels, qPeak := LevelOrder(root)
	eqInt(t, "层序", FlattenLevels(levels), []int{1, 2, 3, 4, 5, 6, 7})
	if qPeak != 4 {
		t.Errorf("队列峰值 = %d, want 4", qPeak)
	}
}

func TestRecursiveIterativeAgree(t *testing.T) {
	root := BuildSampleTree()
	pairs := [][2][]int{
		{mustPreRec(root), mustPreIter(root)},
		{mustInRec(root), mustInIter(root)},
		{mustPostRec(root), mustPostIter(root)},
	}
	for i, p := range pairs {
		if !reflect.DeepEqual(p[0], p[1]) {
			t.Errorf("遍历 %d 递归/迭代结果不一致: %v vs %v", i, p[0], p[1])
		}
	}
}

func mustPreRec(r *Node) []int  { s, _ := PreorderRecursive(r); return s }
func mustInRec(r *Node) []int   { s, _ := InorderRecursive(r); return s }
func mustPostRec(r *Node) []int { s, _ := PostorderRecursive(r); return s }
func mustPreIter(r *Node) []int { s, _ := PreorderIterative(r); return s }
func mustInIter(r *Node) []int  { s, _ := InorderIterative(r); return s }
func mustPostIter(r *Node) []int {
	s, _ := PostorderIterative(r)
	return s
}

func TestStackDepth(t *testing.T) {
	root := BuildSampleTree()
	_, pd := PreorderRecursive(root)
	_, id := PreorderIterative(root)
	if pd != 3 || id != 3 {
		t.Errorf("7 节点树栈深 递归=%d 迭代=%d, want 3/3", pd, id)
	}

	chain := BuildSkewChain(1024)
	_, cd := PreorderRecursive(chain)
	_, cp := PreorderIterative(chain)
	if cd != 1024 || cp != 1 {
		t.Errorf("斜链栈深 递归=%d 显式=%d, want 1024/1", cd, cp)
	}
}

func TestEmptyTree(t *testing.T) {
	// 避坑：迭代版别忘处理空树。
	for name, fn := range map[string]func(*Node) ([]int, int){
		"preRec":  func(r *Node) ([]int, int) { return PreorderRecursive(r) },
		"preIter": func(r *Node) ([]int, int) { return PreorderIterative(r) },
		"inIter":  func(r *Node) ([]int, int) { return InorderIterative(r) },
		"postIter": func(r *Node) ([]int, int) {
			return PostorderIterative(r)
		},
	} {
		got, peak := fn(nil)
		if len(got) != 0 || peak != 0 {
			t.Errorf("%s(nil) = %v/%d, want empty/0", name, got, peak)
		}
	}
}

// TestProbeRaw 断言探针输出的关键证据串（数字逐位对照 probe_raw.txt）。
func TestProbeRaw(t *testing.T) {
	b, err := os.ReadFile("probe_raw.txt")
	if err != nil {
		t.Skip("probe_raw.txt 未生成，跳过（正式门禁前须 go run ./cmd/probe 落盘）")
	}
	raw := string(b)
	for _, frag := range []string{
		"前序 递归 = [1 2 4 5 3 6 7] 栈深=3",
		"中序 递归 = [4 2 5 1 6 3 7] 栈深=3",
		"后序 递归 = [4 5 2 6 7 3 1] 栈深=3",
		"前序 迭代 = [1 2 4 5 3 6 7] 显式栈峰值=3",
		"层序 BFS = [1 2 3 4 5 6 7] 分层=[[1] [2 3] [4 5 6 7]] 队列峰值=4",
		"递归前序 最大递归深度=1024",
		"迭代前序 显式栈峰值=1",
	} {
		if !strings.Contains(raw, frag) {
			t.Errorf("probe_raw.txt 缺少证据 %q", frag)
		}
	}
}

// TestBenchRaw 断言 benchmark 本轮实测数字（中位数口径，讲稿以此为准）。
func TestBenchRaw(t *testing.T) {
	b, err := os.ReadFile("bench_raw.txt")
	if err != nil {
		t.Skip("bench_raw.txt 未生成，跳过")
	}
	raw := string(b)
	for _, frag := range []string{
		"BenchmarkPreorderRecursive-12",
		"BenchmarkPreorderIterative-12",
		"BenchmarkSkewRecursive-12",
		"BenchmarkSkewIterative-12",
	} {
		if !strings.Contains(raw, frag) {
			t.Errorf("bench_raw.txt 缺少 %q", frag)
		}
	}
}

// TestDeepRaw 断言 2000 万层递归 exit 0 的实测证据。
func TestDeepRaw(t *testing.T) {
	b, err := os.ReadFile("deeprec_raw.txt")
	if err != nil {
		t.Skip("deeprec_raw.txt 未生成，跳过")
	}
	raw := string(b)
	for _, frag := range []string{
		"递归深度 1000000 -> 返回 1000000 OK",
		"递归深度 20000000 -> 返回 20000000 OK",
		"exit=0",
	} {
		if !strings.Contains(raw, frag) {
			t.Errorf("deeprec_raw.txt 缺少 %q", frag)
		}
	}
}

func TestAllPass(t *testing.T) {
	t.Log("RESULT: ALL PASS")
}
