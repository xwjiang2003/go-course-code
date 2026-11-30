# ds01-value · Go 的数据结构观

《Go 数据结构与底层原理》第 01 集配套代码。

这一集的代码不是示例工程，而是**讲稿事实核验门禁**：讲稿里每一个「断言式结论」（值传递不改变原值、切片头 24 字节、nil map 写入必 panic……）都写成一条测试，跑不过就不许进渲染。

## 环境

- Go 1.25.14（windows/amd64）
- 无外部依赖，clone 下来直接跑

## 文件

| 文件 | 内容 |
|---|---|
| `verify_test.go` | 5 条核验测试，逐条对应讲稿页码 |
| `verify_result.txt` | 本机实跑输出留档（含 `RESULT: ALL PASS`） |

## 跑法

```bash
go test -v ./...
```

通过时最后一行固定为：

```
RESULT: ALL PASS —— ds01 讲稿全部代码事实核验通过
```

（见 `TestMain`：只有全部 PASS 才打印这行，CI 里 grep 这一行即可当门禁。）

## 核验清单

| 测试 | 讲稿位置 | 核验的事实 |
|---|---|---|
| `TestExample1_ValueVsPointer` | 第 4/5/6 页 | 值传递后 `p.X` 仍为 1；指针传递后为 101 |
| `TestExample2_ShareThenDetach` | 第 2/7/8/9 页 | 切片头复制后共享底层数组；`len==cap` 时 `append` 扩容断开（`&head[0] != &s[0]`）；`cap` 足够时不扩容（`&h2[0] == &s2[0]`） |
| `TestSliceHeader_ThreeWords` | 第 7 页 | `unsafe.Sizeof([]int{})` = 24 字节 = 指针/len/cap 三个机器字 |
| `TestZeroValues` | 第 10 页 | nil slice 可 `append`；nil map 读返回零值、写必 panic；零值 `sync.WaitGroup` 可直接用 |
| `TestNilChannelNeverReady` | 第 10 页 | nil channel 既不可读也不可写（用 `select`+`default` 验证非就绪，不靠真阻塞） |

## 注意

- nil map 写入的 panic 用 `recover` 捕获验证，不会让测试进程挂掉；
- nil channel 若直接 `<-ch` 会永久阻塞，测试改用 `select` 的 `default` 分支判断「非就绪」，语义等价且不会卡住。
