# ds27-graph · 第 27 集《图基础：邻接表/矩阵、BFS/DFS》

本机 Go 实测，全部讲稿数字逐位对照 `probe_raw.txt` 与 `bench_raw.txt`（count=5 中位数）。

## 代码
- `graph.go`：`Graph`（邻接表）、`AddEdge`（无向加两次 / 有向加一次）、`MatrixCells`、`MatrixBytes`、`MinAdjListBytes`、6 节点贯穿样例图 `DemoGraph` 与有向无环图 `DemoDAG`。
- `bfs_dfs.go`：`BFSTrace`（入队即标记）、`DFSTrace`（进入即标记）、`CycleUndirectedTrace`（DFS + parent 判环）、`CycleDirectedTrace`（三色标记判环）。
- `trace.go` / `cmd/probe/main.go` → `probe_raw.txt` + `trace.json`（Go 直接输出断言后的真实步骤给 Remotion，画面不重实现算法）。
- `bench_test.go` → `bench_raw.txt`；`calc_median.py` 取中位数与比值。
- `verify_test.go` → `verify_result.txt`（`RESULT: ALL PASS`）。

## 核心实测
- 6 节点 7 条无向边 = 14 条弧；6×6 矩阵 36 格，有效 14、空格 22（浪费 61.1%）。
- `BFS(0)`：`0,1,2,3,4,5`，7 步（含初始化），最大深度 3；`DFS(0)`：`0,1,3,2,4,5`，12 步（6 进 6 出）。
- 无向环检测 6 次检查触发回边，环 `0-1-3-2-0`；有向 DAG 7 次检查 0 回边；加 `5->2` 后从 2 出发 3 次检查触发 `5->2` 回边。
- 10 万节点、30 万条无向边：邻接矩阵 `n²×1B` = 10,000,000,000 B（10 GB，按公式外推，未真分配）；邻接表最小估算 `24B×n + 4B×600000` = 4,800,000 B（4.8 MB），差 2083.3×。
- 真分配验证：n=10000 矩阵 `[]int8` 100,000,000 B 成功创建并校验对角线；n=100000 邻接表真建 600,000 条弧。

### bench 中位数（count=5）
| 项目 | n=100 | n=1000 | n=3000 / n=10000 |
|---|---:|---:|---:|
| ScanMatrix | 8,520 ns | 709,624 ns | 7,997,341 ns (n=3000) |
| ScanAdj | 547 ns | 5,148 ns | 14,418 ns (n=3000) |
| 比值 | 15.6× | 137.8× | 554.7× |
| BuildMatrix | — | 1,007,617 B | 100,007,936 B (n=10000) |
| BuildAdj | — | 92,288 B | 946,178 B (n=10000) |
| 比值 | — | 10.9× | 105.7× |

## 诚实口径
1. n=100000 的 10 GB 矩阵**按 n²×1B 公式外推**，没有真的申请 10 GB；真分配只做到 n=10000（100 MB），`probe_raw.txt` 的 `REALLOC` 行可查。
2. `MinAdjListBytes` 是 `24B×n + 4B×arcs` 的理论最小估算；真实 `append` 构建因扩容和 `int` 切片（8B/元素）会更高（bench `BuildAdj/n10000` 为 946,178 B、32,195 allocs），预分配容量可显著省下这部分开销。
3. 稀疏图矩阵慢是因为必须扫满 n² 格，邻接表只扫 2m 条弧；稠密图（m 接近 n²/2）时矩阵反而常数更小、随机判边 O(1)。
4. 环检测里「访问标记」的时机因场景而变：遍历为防重复入队/无限递归，判环还要区分父节点或白灰黑三色。
