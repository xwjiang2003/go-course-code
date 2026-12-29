# ds30-topo · 拓扑排序与环检测

《Go 数据结构与底层原理》第 30 集配套代码与实测。所有数字由 `cmd/probe` 与 `bench_test.go` 真跑产出，`verify_test.go` 逐位断言，输出 `RESULT: ALL PASS` 后才进入渲染。

## 文件

- `graph.go`：8 节点 10 条有向边的固定 DAG（`u→v` 表示 u 必须先于 v）与注入回边 `5→0`。
- `kahn.go`：FIFO 入度队列，逐步记录出队、删边、邻居入度 decrements 与降到 0 自动入队；出队数 < n 判环。
- `dfs_topo.go`：白/灰/黑三色 DFS 逆后序，记录 enter/finish 事件、调用栈与完成顺序。
- `cycle_detect.go`：三色回边检测（灰→灰 为环，灰→黑 放行）并还原环路径；`VisitedOnlyReach` 是单一 visited 的诚实对照。
- `trace.go`：断言后直出 `trace.json` 给 Remotion 真实回放，画面不重实现算法。
- `cmd/probe/main.go`：输出 `probe_raw.txt` 并写 `trace.json`。
- `bench_test.go`：Kahn / DFS / 朴素每轮全扫入度，在稀疏 DAG（m=3n）与稠密完全 DAG 上对比。
- `verify_test.go`：逐位断言 probe 26 行、trace 不变量、200 组随机 DAG + 200 组随机有向图（与独立 Floyd-Warshall 金标准对照）、18 个 benchmark 中位数。

## 主图实测（8 节点 10 边）

- 初始入度 `[0 0 0 2 1 2 2 3]`，初始队列 `0 1 2`。
- Kahn 出队：`0 1 2 3 4 5 6 7`，8/8 完成。
- DFS 访问序 `0 3 7 5 6 1 2 4`，完成序 `7 3 6 5 0 1 4 2`，逆后序 `2 4 1 0 5 6 3 7`。
- 两条合法拓扑序不同，证明拓扑序不唯一。
- 注入 `5→0` 后：初始队列 `1 2`，Kahn 只能出队 `1 2 4`，剩余 `{0,3,5,6,7}` 共 5 个节点（环上 2 个 + 被牵连下游 3 个）；三色 DFS 找到回边 `5→0`，环路径 `0→5→0`，5 步中 back=1、tree=3、cross=1。
- 单一 visited 对照：DAG 与含环图都返回「全图可达 8」，无法判环。

## Benchmark（count=5 中位数，ns/op）

| 规模 | Kahn | DFS | 朴素全扫 | Naive/Kahn |
|---|---:|---:|---:|---:|
| 稀疏 m=3n, n=1000 | 64,608 | 66,347 | 504,700 | 7.8× |
| 稀疏 m=3n, n=3000 | 218,589 | 226,504 | 3,277,090 | 15.0× |
| 稀疏 m=3n, n=10000 | 812,738 | 1,082,863 | 36,033,200 | 44.3× |
| 稠密完全, n=100 | 106,768 | 104,979 | 134,698 | 1.26× |
| 稠密完全, n=500 | 2,514,686 | 2,444,257 | 2,627,632 | 1.04× |
| 稠密完全, n=1000 | 6,644,008 | 6,736,302 | 7,914,346 | 1.19× |

**诚实口径**：Kahn 与 DFS 同为 O(n+m)，稀疏图上 Kahn 略快（n=10000 1.33×，且无递归栈）；朴素全扫在稀疏图上明显落后（44.3×），但在稠密完全 DAG 上差距缩到 1.04–1.26×——此时 m 占主导，O(n²) 扫描不再是瓶颈。选 Kahn 还是 DFS 主要由「要不要顺便找环、要不要分层」决定，不是由这点耗时差决定。

## 验收

```bash
go build -o probe.exe ./cmd/probe && ./probe.exe > probe_raw.txt
go test -bench=. -benchtime=200ms -count=5 -run='^$' ./... > bench_raw.txt
go test -count=1 -v ./...        # RESULT: ALL PASS
go vet ./...
gofmt -l .                       # 无输出
go build ./...
```
