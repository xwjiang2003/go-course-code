package ds07list

import "container/list"

// LRU 用哈希 + 双向链表实现固定容量的最近最少使用缓存。
// 第 07 集用它说明：链表的价值在「已知节点、频繁挪动/删除」，
// 不在「插入快」——这正是第 36 集要完整展开的结构。
type LRU struct {
	cap int
	ll  *list.List
	idx map[int]*list.Element
}

type entry struct {
	key   int
	value int
}

// NewLRU 创建容量为 cap 的 LRU。
func NewLRU(cap int) *LRU {
	if cap <= 0 {
		cap = 1
	}
	return &LRU{cap: cap, ll: list.New(), idx: make(map[int]*list.Element, cap)}
}

// Get 命中时把节点拎到队头——O(1) 指针操作，不搬移任何元素。
func (c *LRU) Get(key int) (int, bool) {
	e, ok := c.idx[key]
	if !ok {
		return 0, false
	}
	c.ll.MoveToFront(e)
	return e.Value.(*entry).value, true
}

// Put 写入；容量满时淘汰队尾。两者都是常数步的指针操作。
func (c *LRU) Put(key, value int) {
	if e, ok := c.idx[key]; ok {
		e.Value.(*entry).value = value
		c.ll.MoveToFront(e)
		return
	}
	e := c.ll.PushFront(&entry{key: key, value: value})
	c.idx[key] = e
	if c.ll.Len() > c.cap {
		tail := c.ll.Back()
		c.ll.Remove(tail)
		delete(c.idx, tail.Value.(*entry).key)
	}
}

// Len 返回当前缓存条目数。
func (c *LRU) Len() int { return c.ll.Len() }
