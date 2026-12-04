# ds07-list · 链表与 container/list 讲稿门禁

第 07 集讲稿里每个数字、每个「理论 vs 实测」的反转，都必须能在这里跑出来。

## 文件

| 文件 | 用途 |
|---|---|
| `list_vs_slice.go` | 地址轨迹：`TraceSlice` / `TraceList`，按 64B cache line 切格 |
| `cmd/trace/main.go` | 打印 8 个数的地址步长与 cache line 占用 |
| `trace_raw.txt` | 本机 Go 1.25.14 实测原始输出 |
| `bench_test.go` | 12 组 benchmark：追加 / 头插 / 遍历 / 已知节点删除 / 装箱 / 大元素 / 小规模 |
| `bench_raw.txt` / `bench_extra_raw.txt` | `-count=5 -benchtime=200ms` 五轮原始输出 |
| `lru.go` | 用 `container/list` 写的简易 LRU（为第 36 集埋伏笔） |
| `verify_test.go` | 讲稿全部事实断言，末尾输出 `RESULT: ALL PASS` |
| `verify_result.txt` | 门禁输出留档 |

## 关键事实（Go 1.25.14 / Core Ultra 5 338H）

### 地址密度（8 个数）

| 容器 | 元素大小 | 相邻步长 | 跨度 | cache line 占用 |
|---|---|---|---|---|
| `[]int` | 8B | 8B | 56B | **1 条** |
| `container/list` 连续插入 | 40B (`Element`) | 48B | 336B | **7 条** |
| `container/list` 增删 churn 后 | 40B | 96B（前 3 段） | 480B | **9 条** |

**注意**：链表节点不是「随机散落」——Go 分配器把同尺寸对象连续放在 span 上，步长固定。真正的差距是**密度 7 倍**和**指针依赖链**（必须先读 `next` 才知道下一个地址，预取器无法提前工作）。讲稿不得说成「节点随机散落」。

### 性能（五轮中位数，N=1024）

| 场景 | slice | list | 谁赢 |
|---|---|---|---|
| 追加 1024 | 345.8 ns / 0 alloc | 27,314 ns / 1793 alloc | slice **79×** |
| 追加 8 个 | 3.95 ns / 0 alloc | 206.4 ns / 9 alloc | slice **52×** |
| 头插 1024 | 29,770 ns / 0 alloc | 26,243 ns / 1793 alloc | list 只快 **1.13×** |
| 顺序遍历 1024 | 292.1 ns | 1,550 ns | slice **5.3×** |
| 已知节点删除（8B 元素） | 27.10 ns | 30.14 ns | slice 略快 **1.11×** |
| 已知节点删除（128B 元素） | 707.9 ns | 27.76 ns | list **25.5×** |
| `any` 断言 vs 直接取值 | 0.276 ns | 0.561 ns | 直接取值 **2.03×** |

## 讲稿的三个反直觉点（已写进 verify）

1. **「链表 O(1) 插入更快」在追加场景是错的**：插 1024 个数慢 79 倍，多 1793 次分配。复杂度数的是步数，benchmark 数的是纳秒。
2. **链表理论最强的两个场景，实测并没赢**：头插只快 13%；已知节点删除小元素下反而慢 11%。因为 slice 的 `copy` 在连续内存上走 memmove，1024 个 int 只有 8KB，一次搬完比分配节点还便宜。
3. **元素大小会翻转结论**：元素换成 128B（`[16]int`），slice 搬移 128KB 要 708ns，链表只改两个指针 27.8ns——这时链表快 25.5 倍。「什么时候该用链表」的判据是元素大小 + 是否持有稳定句柄，不是复杂度符号。

## 运行

```bash
go test -v ./...          # 门禁，末尾 RESULT: ALL PASS
go run ./cmd/trace        # 地址轨迹
go test -run '^$' -bench . -benchmem -count=5 -benchtime=200ms ./...
```
