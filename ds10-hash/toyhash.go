// Package ds10hash 是第 10 集的玩具哈希表：自己实现两种冲突解法，
// 用真实碰撞数与探测次数说明「两个不同的 key 撞进同一个格子怎么办」。
package ds10hash

// fnv1a 是 32 位 FNV-1a，用作讲稿里的「一个普通哈希函数」。
func fnv1a(s string) uint32 {
	const (
		offset = uint32(2166136261)
		prime  = uint32(16777619)
	)
	h := offset
	for i := 0; i < len(s); i++ {
		h ^= uint32(s[i])
		h *= prime
	}
	return h
}

// badHash 故意只用字符串长度，制造大量碰撞，演示坏哈希退化成线性扫描。
// 这是真实会犯的错：key 长度分布窄，12 个 key 只剩 4 种哈希值。
func badHash(s string) uint32 { return uint32(len(s)) }

type entry struct {
	key string
	val int
}

// Chained 是拉链法：每个桶挂一条链。
type Chained struct {
	buckets [][]entry
	size    int
	hash    func(string) uint32
}

func NewChained(nbucket int, hash func(string) uint32) *Chained {
	if hash == nil {
		hash = fnv1a
	}
	return &Chained{buckets: make([][]entry, nbucket), hash: hash}
}

func (c *Chained) idx(key string) int { return int(c.hash(key) % uint32(len(c.buckets))) }

// Put 返回是否新建了一个条目；key 已存在则只更新值。
func (c *Chained) Put(key string, val int) bool {
	i := c.idx(key)
	for k := range c.buckets[i] {
		if c.buckets[i][k].key == key {
			c.buckets[i][k].val = val
			return false
		}
	}
	c.buckets[i] = append(c.buckets[i], entry{key, val})
	c.size++
	return true
}

// Get 返回 (值, 是否找到, 比较过的条目数)。比较次数用于讲稿统计探测代价。
func (c *Chained) Get(key string) (int, bool, int) {
	i := c.idx(key)
	cmp := 0
	for _, e := range c.buckets[i] {
		cmp++
		if e.key == key {
			return e.val, true, cmp
		}
	}
	return 0, false, cmp
}

func (c *Chained) Size() int { return c.size }

// OpenAddr 是开放寻址（线性探测），用墓碑标记删除。
type OpenAddr struct {
	slots []*entry
	dead  []bool
	size  int
	hash  func(string) uint32
}

func NewOpenAddr(capacity int, hash func(string) uint32) *OpenAddr {
	if hash == nil {
		hash = fnv1a
	}
	if capacity < 4 {
		capacity = 4
	}
	return &OpenAddr{slots: make([]*entry, capacity), dead: make([]bool, capacity), hash: hash}
}

func (o *OpenAddr) start(key string) int { return int(o.hash(key) % uint32(len(o.slots))) }

// Put 线性探测找第一个空槽（空槽或墓碑）。返回是否新建条目。
func (o *OpenAddr) Put(key string, val int) bool {
	n := len(o.slots)
	for probe := 0; probe < n; probe++ {
		i := (o.start(key) + probe) % n
		if o.slots[i] == nil || o.dead[i] {
			o.slots[i] = &entry{key, val}
			o.dead[i] = false
			o.size++
			return true
		}
		if o.slots[i].key == key {
			o.slots[i].val = val
			return false
		}
	}
	return false
}

// Get 线性探测到空槽即停（墓碑不停）。返回 (值, 是否找到, 探测过的槽数)。
func (o *OpenAddr) Get(key string) (int, bool, int) {
	n := len(o.slots)
	for probe := 0; probe < n; probe++ {
		i := (o.start(key) + probe) % n
		if o.slots[i] == nil {
			return 0, false, probe + 1
		}
		if !o.dead[i] && o.slots[i].key == key {
			return o.slots[i].val, true, probe + 1
		}
	}
	return 0, false, n
}

func (o *OpenAddr) Size() int { return o.size }
