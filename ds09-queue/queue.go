// Package ds09queue 第 09 集：队列与双端队列。
//
// 本包把「同一批格子两种摆法」做成可对照的实现：
//   - NaiveQueue：slice + q = q[1:] 出队，窗口向右啃食，容量被吃掉；
//   - RingQueue：固定数组 + head/tail 取模，格子循环复用，底层数组地址恒定；
//   - Deque：环形双端队列，两端都能进出。
//
// 关键结论（本机实测）：q = q[1:] 出队本身是 O(1) 窗口滑动，不是搬移；
// 真正的代价在窗口滑到底后 append 触发的整段扩容拷贝。
package ds09queue

import "unsafe"

// NaiveQueue 是最直觉的 slice 队列：尾部入队、头部 q=q[1:] 出队。
// 出队是常数步（只移动切片起点），但每出队一次，cap 就少一格；
// 窗口滑到带尾时 append 会扩容并整段拷贝。
type NaiveQueue struct {
	q []int
}

func NewNaive(capHint int) *NaiveQueue {
	return &NaiveQueue{q: make([]int, 0, capHint)}
}

func (n *NaiveQueue) Push(v int) { n.q = append(n.q, v) }

func (n *NaiveQueue) Pop() int {
	v := n.q[0]
	n.q = n.q[1:]
	return v
}

func (n *NaiveQueue) Len() int { return len(n.q) }
func (n *NaiveQueue) Cap() int { return cap(n.q) }

// RingQueue 是环形队列：固定数组 + 取模。buf 多留一格，
// 用 (tail+1)%len(buf) == head 判满、head == tail 判空，不需要额外的 size 字段。
type RingQueue struct {
	buf        []int
	head, tail int
}

// NewRing 建一个可容纳 capacity 个元素的环形队列（内部多留一格）。
func NewRing(capacity int) *RingQueue {
	return &RingQueue{buf: make([]int, capacity+1)}
}

func (r *RingQueue) Push(v int) bool {
	if (r.tail+1)%len(r.buf) == r.head {
		return false // 满
	}
	r.buf[r.tail] = v
	r.tail = (r.tail + 1) % len(r.buf)
	return true
}

func (r *RingQueue) Pop() (int, bool) {
	if r.head == r.tail {
		return 0, false // 空
	}
	v := r.buf[r.head]
	r.head = (r.head + 1) % len(r.buf)
	return v, true
}

func (r *RingQueue) Len() int {
	if r.tail >= r.head {
		return r.tail - r.head
	}
	return len(r.buf) - r.head + r.tail
}

func (r *RingQueue) Cap() int         { return len(r.buf) - 1 }
func (r *RingQueue) BufAddr() uintptr { return uintptr(unsafe.Pointer(&r.buf[0])) }

// NaiveAddr 返回 slice 底层数组起始地址，用于观测出队后的窗口滑动与扩容。
func (n *NaiveQueue) BufAddr() uintptr {
	if len(n.q) == 0 {
		return 0
	}
	return uintptr(unsafe.Pointer(&n.q[0]))
}

// Deque 是环形双端队列：头尾都能进出，四个操作都是常数步。
type Deque struct {
	buf        []int
	head, tail int
}

func NewDeque(capacity int) *Deque {
	return &Deque{buf: make([]int, capacity+1)}
}

func (d *Deque) PushBack(v int) bool {
	if (d.tail+1)%len(d.buf) == d.head {
		return false
	}
	d.buf[d.tail] = v
	d.tail = (d.tail + 1) % len(d.buf)
	return true
}

func (d *Deque) PopFront() (int, bool) {
	if d.head == d.tail {
		return 0, false
	}
	v := d.buf[d.head]
	d.head = (d.head + 1) % len(d.buf)
	return v, true
}

func (d *Deque) PushFront(v int) bool {
	if (d.tail+1)%len(d.buf) == d.head {
		return false
	}
	d.head = (d.head - 1 + len(d.buf)) % len(d.buf)
	d.buf[d.head] = v
	return true
}

func (d *Deque) PopBack() (int, bool) {
	if d.head == d.tail {
		return 0, false
	}
	d.tail = (d.tail - 1 + len(d.buf)) % len(d.buf)
	return d.buf[d.tail], true
}

func (d *Deque) Len() int {
	if d.tail >= d.head {
		return d.tail - d.head
	}
	return len(d.buf) - d.head + d.tail
}
