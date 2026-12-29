# ds31-bfs · 词阶梯与路径规划

《Go 数据结构与底层原理》第 31 集配套代码与实测。所有数字由 `cmd/probe` 与 `bench_test.go` 真跑产出，`verify_test.go` 逐位断言，输出 `RESULT: ALL PASS` 后才进入渲染。

## 文件

- `graph.go`：16 词真实英文词表（`hot`→`dig`）、26³=17576 个 3 字母串全集（仅用于规模压测，非词典）、`PairBuild`（两两 O(N²·L)）与 `WildcardBuild`（通配符模式桶）。
- `bfs.go`：按层 BFS 真实回放，记录每层新节点、队列、prev 与 dist，首次命中终点即停。
- `bidirectional.go`：两端同步逐层扩散的双向 BFS，记录每轮两端新增集合、相遇词与展开节点数。
- `trace.go`：断言后直出 `trace.json` 给 Remotion 真实回放，画面不重实现算法。
- `cmd/probe/main.go`：输出 `probe_raw.txt` 并写 `trace.json`。
- `bench_test.go`：建图（Pair vs Wildcard，N=200/1000/5000）与搜索（BFS vs BiBFS，n=2000 与全集），预建同一张图只测搜索本身。
- `verify_test.go`：逐位断言 probe 43 行、trace 不变量、300 组随机词表与独立 PairBuild 交叉对照、10 个 benchmark 中位数。

## 主图实测（16 词 27 边）

- 两两建图比较 120 次 vs 通配符桶 27 次，模式桶 29 个；`*ot` = `dot hot lot`，`*og` = `bog cog dog hog log`，`d*g` = `dig dog`。
- BFS：展开 13 个节点，`dist[dig]=3`，最短路径 `hot → dot → dog → dig`。
- 双向 BFS：第一轮前端扩 `dot hit hog hop lot`、后端扩 `big dim dog`；第二轮前端扩到 `dog` 命中，展开 7 个节点、路径同为 `hot → dot → dog → dig`（13 → 7，1.86×）。
- 全集 17576 串：两两比较 154,449,100 次 vs 通配符 659,100 次（234.3×）；单向 BFS 展开 4,033 vs 双向 77（52.4×），距离都为 3。

## Benchmark（count=5 中位数，ns/op）

| 建图规模 | PairBuild | WildcardBuild | Pair/Wild | 内存 Pair / Wild |
|---|---:|---:|---:|---:|
| 200 | 72,062 | 100,748 | 0.72× | 11,032 B/8 vs 115,200 B/1,227 |
| 1000 | 1,832,062 | 844,952 | 2.17× | 158,512 B/2,044 vs 737,261 B/9,124 |
| 5000 | 34,264,483 | 30,114,433 | 1.14× | 5,413,291 B/29,973 vs 10,581,872 B/107,832 |

| 搜索（预建同图） | BFS | BiBFS | BFS/Bi | 内存 BFS / Bi |
|---|---:|---:|---:|---:|
| n=2000 均匀取样 | 117,793 | 700,820 | 0.17× | 36,168 B/21 vs 150,256 B/66 |
| 17576 全集 | 7,571,557 | 300,709 | 25.18× | 2,937,240 B/163 vs 442,576 B/63 |

**诚实口径（本集核心反直觉点）**：
1. 通配符桶把候选比较次数压了 234.3 倍，但在 3 字母串上每桶平均 26 个词、map 与切片分配重，真实建图耗时小词表反而慢 1.4×，大词表只快 1.14× 且内存翻倍、分配数多 3.6×；词长更长、桶更稀疏时通配符才真正发挥优势。
2. 双向 BFS 在搜索空间大、两端扇形明显时快 25.18×、展开节点少 52.4×；小图上额外 map 开销让它慢 5.9×。比较次数少 ≠ 真实耗时一定赢，必须量。

## 验收

```bash
go build -o probe.exe ./cmd/probe && ./probe.exe > probe_raw.txt
go test -bench=. -benchtime=200ms -count=5 -run='^$' ./... > bench_raw.txt
go test -count=1 -v ./...        # RESULT: ALL PASS
go vet ./...
gofmt -l .                       # 无输出
go build ./...
```
