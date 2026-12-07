# ds11-map：map 底层与扩容搬迁（第 11 集配套代码）

本机 Go 1.25.14，Intel Core Ultra 5 338H。全部数字可由下面命令复现。

> ⚠️ Go 1.24 起 map 默认换成 Swiss Table 实现，经典 `hmap`/`bmap`/溢出桶/渐进搬迁要用
> `GOEXPERIMENT=noswissmap` 关闭它才能复现。本集讲的是经典实现（线上大量 Go 1.23 及以下代码仍是它）。

## 复现

```bash
env GOEXPERIMENT=noswissmap go run ./cmd/trace                                             # hmap 字段 / 桶剖面 / 扩容二分裂 / 溢出 / 遍历顺序
env GOEXPERIMENT=noswissmap go test -run '^$' -bench . -benchmem -benchtime=1s -count=3 ./...  # benchmark
env GOEXPERIMENT=noswissmap go test -v ./...                                                # 门禁，结尾输出 RESULT: ALL PASS
```

## 翻倍触发与渐进搬迁

逐 key 插入，观察 hmap 头部（count / B / buckets / oldbuckets / nevacuate）：

| count | B | buckets | oldbuckets | nevacuate |
|---|---|---|---|---|
| 8 | 0 | 1 | nil | 0 |
| 9 | 1 | 2 | nil | 1 |
| 14 | 2 | 4 | nil | 2 |
| **27** | 3 | 8 | **yes** | 2 |
| 28 | 3 | 8 | yes | 3 |
| **32** | 3 | 8 | **nil** | 4 |
| **53** | 4 | 16 | yes | 1 |
| 60 | 4 | 16 | nil | 8 |

负载临界 6.5：count=27 时 27÷4=6.75 触发 4→8 桶；count=53 时 53÷8=6.625 触发 8→16 桶。
旧桶数组在 count=27~31 之间存活，nevacuate 从 2 走到 4，到 32 才清空——**扩容是渐进的，每次只搬两个桶**。

## 桶号只看哈希低位（二分裂实证）

20 个 key 在扩容前记录旧桶号，搬迁完成后查新桶号。桶数从 4→8，新桶号只能是 `old` 或 `old+4`：

| 关系 | 个数 |
|---|---|
| 原位（new = old） | 8 |
| 偏移（new = old + 4） | 12 |
| 越界 | **0** |

这就是「低位选桶」的直接证据：翻倍只多出一位低位，每个旧桶一分成二。

## 桶剖面与溢出

一个 bmap：`tophash[8]` + `key[8]` + `value[8]` + `overflow` = **208 字节**。高 8 位 tophash 只是快速筛选标签，真正比较的是键。

300 个 key → B=6、64 个主桶、noverflow=4。八槽满了就挂溢出桶串成链，溢出桶一多查找就得顺着链走。

## 遍历无序

同一个 16 键 map 连续 `range` 5 次，前 6 个 key 每次都不同（如 k11/k09/k01/k06/k07 开头）。两个原因叠加：随机起始桶与槽、扩容期间新旧双轨并存。

## 预分配的代价

插入 1024 个键（3 轮中位数）：

| 方式 | ns/op | allocs/op |
|---|---|---|
| 不预估容量 | 57,788 | 64 |
| `make(map, 1024)` | 25,633 | 6 |

约 **2.25×** 差距——能估容量就估，别让 map 反复翻倍搬迁。

## 讲稿事实的可验证性

`verify_test.go` 逐条断言 trace 与 benchmark 的每个数字：翻倍触发点、oldbuckets 存活窗口、二分裂 8/12/0、208 字节桶布局、300 key→64 桶 4 溢出、遍历首 key 不同、预分配加速比，以及现场 `unsafe` 读 hmap 与槽位。`go test -v ./...` 末尾输出 `RESULT: ALL PASS`。
