package ds12

import (
	"strconv"
	"sync"
)

// ---- 方案一：Mutex + map（写多读少也安全）----
type MutexMap struct {
	mu sync.Mutex
	m  map[string]int
}

func NewMutexMap() *MutexMap { return &MutexMap{m: make(map[string]int)} }
func (s *MutexMap) Put(k string, v int) {
	s.mu.Lock()
	s.m[k] = v
	s.mu.Unlock()
}
func (s *MutexMap) Get(k string) (int, bool) {
	s.mu.Lock()
	v, ok := s.m[k]
	s.mu.Unlock()
	return v, ok
}

// ---- 方案二：RWMutex + map（读多写少，读可并发）----
type RWMap struct {
	mu sync.RWMutex
	m  map[string]int
}

func NewRWMap() *RWMap { return &RWMap{m: make(map[string]int)} }
func (s *RWMap) Put(k string, v int) {
	s.mu.Lock()
	s.m[k] = v
	s.mu.Unlock()
}
func (s *RWMap) Get(k string) (int, bool) {
	s.mu.RLock()
	v, ok := s.m[k]
	s.mu.RUnlock()
	return v, ok
}

// ---- 方案三：sync.Map（读多写少 / key 稳定场景官方推荐）----
type SyncMap struct{ m sync.Map }

func NewSyncMap() *SyncMap             { return &SyncMap{} }
func (s *SyncMap) Put(k string, v int) { s.m.Store(k, v) }
func (s *SyncMap) Get(k string) (int, bool) {
	v, ok := s.m.Load(k)
	if !ok {
		return 0, false
	}
	return v.(int), true
}

// ---- 方案四：分片 map（16 片，按 key 哈希分流，降低锁竞争）----
const shards = 16

type ShardMap struct {
	shards [shards]struct {
		mu sync.RWMutex
		m  map[string]int
	}
}

func NewShardMap() *ShardMap {
	s := &ShardMap{}
	for i := range s.shards {
		s.shards[i].m = make(map[string]int)
	}
	return s
}

// fnv1a32 用 key 低位选片，和 map 用哈希低位选桶的思路一致。
func fnv1a32(k string) uint32 {
	var h uint32 = 2166136261
	for i := 0; i < len(k); i++ {
		h ^= uint32(k[i])
		h *= 16777619
	}
	return h
}
func shardOf(k string) int { return int(fnv1a32(k) & (shards - 1)) }
func (s *ShardMap) Put(k string, v int) {
	sh := &s.shards[shardOf(k)]
	sh.mu.Lock()
	sh.m[k] = v
	sh.mu.Unlock()
}
func (s *ShardMap) Get(k string) (int, bool) {
	sh := &s.shards[shardOf(k)]
	sh.mu.RLock()
	v, ok := sh.m[k]
	sh.mu.RUnlock()
	return v, ok
}

// keyOf 生成固定格式的 key，供 benchmark 复用。
func keyOf(i int) string { return "key-" + strconv.Itoa(i) }
