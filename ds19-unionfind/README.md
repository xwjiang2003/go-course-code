# ds19 并查集（路径压缩与按秩合并）

对应《Go数据结构与底层原理》第 19 集。回答一个问题：两个元素是不是同一个集合。

## 文件
- `uf.go`：三种模式——`Naive`（不压缩不按秩）/ `Compress`（路径压缩）/ `ByRank`（压缩+按秩），含 `Find`/`Union`/`Connected`/`Height`/`MaxHeight`/`CountRoots`。
- `connected_components.go`：并查集数连通分量 + BFS 独立基准。
- `cmd/probe/main.go`：实测输出（树高、find 访问节点数、分量数）。
- `bench_test.go`：find 耗时中位数（count=5）。
- `verify_test.go`：正确性门禁 + `RESULT: ALL PASS`。

## 实测（本轮 raw，xorshift 可复现）
- 路径压缩拍平：链 3→2→1→0 树高 **3→1**。
- 100 万元素顺序合并后最大树高：朴素 **999999**，只路径压缩 **999999**，压缩+按秩 **1**。
  - 🔴 诚实口径：顺序合并时 union 的 find 只碰到根节点，路径压缩没机会发力；压缩靠「查询」摊平、按秩靠「合并时控高」，两者互补。
- 2 万元素各 find 一次累计访问节点数：朴素 **200049998** vs 压缩 **39997** = **5001.63×**。
- 耗时（链长 2 万，find 末端，count=5 中位数）：朴素 **936.98ms** vs 压缩 **1.00ms**（932.97×） vs 压缩+按秩 **654.9µs**（1430.72×）。
- 连通分量：100 万元素顺序 union 后 = 1；随机图三种模式分量数与 BFS 一致（219）。

数字逐位对照 `probe_raw.txt` / `bench_raw.txt`。

## 门禁
`go test -count=1 -v ./...` + `go vet ./...` + `gofmt -l .`（空）+ `go build ./...` 全过；`verify_test.go` 输出 `RESULT: ALL PASS`。

复现实测：`go build -o bin/probe ./cmd/probe && cd cmd/probe && ../../bin/probe`（别用 `go run`，会包装子进程退出码）。
