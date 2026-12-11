# ds13 · sync.Map 源码与性能陷阱

第 13 集讲稿的代码核验与实测数据源。所有讲稿数字逐位对照本目录的 raw 文件。

## 🔴 关键前提：Go 1.25 默认已不是 read/dirty

本机 `go version go1.25.14`。Go 1.24 起 sync.Map 底层实验性切换到 `HashTrieMap`（`goexperiment.synchashtriemap`），Go 1.25 默认启用：

```
# 默认：sync.Map 只有一个字段 m = HashTrieMap（size 48）
sync.Map size=48 fields=2   m  type=sync.HashTrieMap

# 关掉实验：回到经典 read/dirty 结构（size 32）
env GOEXPERIMENT=nosynchashtriemap go run ./cmd/layout
sync.Map size=32 fields=5   mu/read/dirty/misses
```

**本集讲的是经典 read/dirty 实现，所有实测都加了 `GOEXPERIMENT=nosynchashtriemap`。** 讲稿必须点明这一版本差异，否则观众在 Go 1.25 上翻源码会对不上。这和第 11 集 `noswissmap` 是同一类版本坑。

## 实测命令

```bash
env GOEXPERIMENT=nosynchashtriemap go run ./cmd/probe > probe_raw.txt
env GOEXPERIMENT=nosynchashtriemap go test -run '^$' -bench . -benchtime=200ms -count=5 > bench_raw.txt
env GOEXPERIMENT=nosynchashtriemap go test -run '^$' -bench ConcurrentRead -benchtime=600ms -count=5 > concurrent_raw.txt
env GOEXPERIMENT=nosynchashtriemap go vet ./cmd/copybug > copybug_vet.txt
env GOEXPERIMENT=nosynchashtriemap go test -v ./... > verify_result.txt
```

## probe_raw.txt：read/dirty/misses 状态转换实证

| 步骤 | read.len | amended | dirty.len | misses | 讲稿结论 |
|---|---|---|---|---|---|
| 零值 Map | 0 | false | 0 | 0 | 零值可用 |
| Store(k1) | 0 | true | 1 | 0 | 首次写只建 dirty，read 仍空 |
| Store(k2) | 0 | true | 2 | 0 | 继续写只进 dirty |
| Load(k1) miss | 0 | true | 2 | 1 | 读不到就去 dirty 找，miss+1 |
| Load(k1) miss 第二次 | 2 | false | 0 | 0 | misses 达到 len(dirty)=2，提升 |
| Load(k1) | 2 | false | 0 | 0 | 提升后 read 命中，锁都不用 |
| Store(k1,100) | — | — | — | — | entry 同地址、read 指针同，只换 entry.p（原子替换） |
| Store(k3) | 2 | true | 3 | 0 | 写新键，dirty 从 read 重建 |

## bench_raw.txt + concurrent_raw.txt：五场景中位数 ns/op

| 场景 | sync.Map | RWMutex+map | 结论 |
|---|---|---|---|
| 并发读（8 稳定键） | **1.40** | 116.30 | 无锁读，约两个数量级差距（本集主场） |
| 串行读多写少（8 键） | 28.89 | 34.17 | 单线程下优势很小 |
| 串行读（128 键） | 28.75 | 30.53 | 大键集基本持平 |
| 写多读少（覆盖 8 键） | **120.60** | 69.46 | sync.Map **反而慢 1.74×**（本集反直觉核心） |
| key 变动（每次新键） | 772.20 | 781.70 | 都慢，sync.Map 双结构维护成负担 |

受单次调度影响，数字为 count=5 取中位数。并发读的 sync.Map 绝对值波动大（1.3~7.5ns），但每轮都远快于 RWMutex，比值稳定。

## 复制 bug 实证

`go vet` 报警：`assignment copies lock value to copied: sync.Map contains sync.noCopy`（见 copybug_vet.txt）。运行结果里 `original` 竟然也能看到复制后写入的键——因为 dirty 是 map，浅拷贝共享底层，**行为未定义，绝不能依赖**。官方注释：`A Map must not be copied after first use.`

## G1 门禁

`gofmt -l`（无输出）、`go vet`（无输出）、`go build`、`go test -v`（`RESULT: ALL PASS`）全部通过。
