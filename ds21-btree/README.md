# ds21-btree · B/B+ 树（数据库索引为什么用多叉树）

第 21 集配套代码。一个**简化 B+ 树**：顺序插入 + 满节点分裂、内部节点只存分隔键、叶子存全部键值并用 `next` 串成链。不实现删除与再平衡，只覆盖讲稿里的 Search / Range / 树高 / 磁盘 IO 计数。

## 文件

| 文件 | 作用 |
|---|---|
| `bplustree.go` | B+ 树实现：Insert / Search / Range / Height / 叶链校验 |
| `height_compare.go` | 二叉树与 B+ 树的树高、范围查询节点访问数对照 |
| `cmd/probe/main.go` | 输出 `probe_raw.txt`（树高、IO、扇出、范围查询） |
| `bench_test.go` | 输出 `bench_raw.txt`（map / 二分 / B+ 树查找耗时） |
| `verify_test.go` | 断言全部代码事实，末尾 `RESULT: ALL PASS` |

## 复现

```bash
go test -count=1 -v ./...     # verify_result.txt
go vet ./...
gofmt -l .                    # 无输出
go build ./...
go build -o bin/probe ./cmd/probe && bin/probe.exe   # probe_raw.txt
go test -run '^$' -bench . -benchtime=2s -count=5    # bench_raw.txt
```

## 本轮实测（讲稿数字逐位对照 raw）

- 扇出：4KB 页 / (8B 键 + 8B 指针) = **256** 个键
- 同 100 万条数据：二叉树树高 **20**，B+ 树理论与实际树高均 **3**
- 单点查找磁盘 IO（访问节点数）：二叉树 **20** 次 vs B+ 树 **3** 次，**6.67×**
- 范围查询 `[500000,500100)` 节点访问数：二叉树模拟 **140** vs B+ 树 **4**（定位 3 + 沿叶链 1），**35×**
- 内存查找耗时中位数（count=5）：map **29.76ns** / 有序数组二分 **364.1ns** / B+ 树 **479.8ns**

## 诚实口径

内存里 map 最快，B+ 树反而慢约 16 倍——**B+ 树赢在磁盘 IO 次数，不是内存比较次数**。数据库索引的数据在磁盘上，一次磁盘页读取比一次内存比较贵几个数量级，所以「少读盘」比「少比较」重要。

二叉树不是不行，是**一个节点只装一个键**导致层数高；B+ 树把一个页塞满键，扇出大、层数低。别把 B+ 树说成「平衡二叉树」——它是多叉平衡树，叶子用链表串起来才让范围查询变成顺序读。
