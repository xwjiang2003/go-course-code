# ds28-shortest · 第 28 集《最短路：松弛、Dijkstra 堆优化、负权边与 Bellman-Ford》

本机 Go 实测，全部讲稿数字逐位对照 `probe_raw.txt` 与 `bench_raw.txt`（count=5 中位数）。

## 代码
- `graph.go`：`Edge` / `Graph`（邻接表 + 原始边序）、6 节点非负权主图 `MainGraph`（11 条有向边）、4 节点负权反例 `NegGraph`、负环对照 `NegCycleGraph`。
- `dijkstra.go`：`Relax`（唯一松弛动作，不可达源保护）、`DijkstraNaiveTrace`（O(n²) 扫描逐轮锁定与松弛，负权时记录被拒绝的 `Refused`）。
- `dijkstra_heap.go`：`ItemHeap` 复用 `container/heap` 小根堆（第 18 集原语），`DijkstraHeapTrace` 用 `it.Dist > dist[it.Node]` 做 lazy deletion，处理重复入堆。
- `bellmanford.go`：`BellmanFordTrace`（n-1 轮全边松弛 + 第 n 轮负环检测）、`RestorePath`（沿 prev 从终点回溯）。
- `trace.go` / `cmd/probe/main.go` → `probe_raw.txt` + `trace.json`（Go 断言后直出 Remotion，画面不重实现算法）。
- `bench_test.go` → `bench_raw.txt`；`calc_median.py` 取中位数与比值。
- `verify_test.go` → `verify_result.txt`（`RESULT: ALL PASS`；300 组随机图与独立 Floyd-Warshall 交叉对照）。

## 核心实测
- 主图从 0 出发：`dist=[0 3 2 8 10 10]`，`prev=[-1 2 0 1 3 3]`，朴素锁定顺序 `0,2,1,3,4,5`，扫描 36 次（6×6）；堆优化 `order=[0 2 1 3 5 4]`，`pushes=9 pops=9 stales=3 relaxOK=8`，dist/prev 与朴素版完全一致。
- 路径还原到 5：`[0 2 1 3 5]`。关键松弛：`0→1` 得 4 后被 `0→2→1` 改为 3；`2→3` 得 10 后被 `1→3` 改为 8；`2→4` 得 12 后被 `3→4` 改为 10。
- 负权反例 `0→1(2), 0→2(3), 2→1(-2), 1→3(1)`：Dijkstra 锁定 1=2 后拒绝 `2→1` 的 `1 < 2`，得 `dist=[0 2 3 3]`（错）；Bellman-Ford 三轮松弛得 `dist=[0 1 3 2]`（对），路径 `[0 2 1 3]`。
- 负环对照：环 `1→2→1` 权重 −2，第 4 轮（n=4）仍松弛 → `negCycle=true`。

### bench 中位数（count=5，稀疏连通图 m=3n）
| n | Naive | Heap | Naive/Heap | BF | BF/Heap |
|---:|---:|---:|---:|---:|---:|
| 1000 | 579,999 ns | 99,569 ns | 5.8× | 19,853 ns | 0.2× |
| 3000 | 4,676,355 ns | 378,504 ns | 12.4× | 120,918 ns | 0.3× |
| 10000 | 47,596,720 ns | 1,453,603 ns | 32.7× | — | — |

## 诚实口径
1. Dijkstra 遇到负权边失效是**原理性**的：节点一旦锁定就不再重看，负权可以推翻已锁定的距离，不是实现 bug。
2. 堆优化省时间但**不省内存**：n=10000 时 Naive 92,160 B / 2 allocs，Heap 446,600 B / 20,933 allocs；重复入堆靠 lazy deletion 跳过过期条目（主图 push 9 次、stale 3 次）。
3. 本轮 benchmark 的 BF 在稀疏链骨架图上因边序有利且提前收敛，实测反而比堆快（19,853 vs 99,569 ns），不能一刀切说「堆比 BF 快」；BF 的代价体现在一般图最坏 O(nm)，收益是能处理负权与负环。
4. 朴素版 O(n²) 与堆版 O((n+m)log n) 的差距随 n 增长从 5.8× 放大到 32.7×，这是复杂度差异的实际体现。
