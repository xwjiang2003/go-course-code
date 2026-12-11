package ds13

import (
	"sync"
	"testing"
)

// 四种负载 × 两种实现。key 用 int，避免字符串格式化开销主导结果。
// 读多写少 = 预填少量稳定 key，90% 读；key 变动 = 每次写新 key（触发 dirty 重建与提升）。

func newRWMutexMap() *rwMutexMap {
	return &rwMutexMap{m: make(map[any]any)}
}

type rwMutexMap struct {
	mu sync.RWMutex
	m  map[any]any
}

func (s *rwMutexMap) Load(k any) (any, bool) {
	s.mu.RLock()
	v, ok := s.m[k]
	s.mu.RUnlock()
	return v, ok
}

func (s *rwMutexMap) Store(k, v any) {
	s.mu.Lock()
	s.m[k] = v
	s.mu.Unlock()
}

// ---------- 场景1 读多写少、key 稳定（sync.Map 主场）----------
func BenchmarkSyncMap_ReadHeavy(b *testing.B) {
	var m sync.Map
	for i := 0; i < 8; i++ {
		m.Store(i, i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Load(i % 8)
	}
}

func BenchmarkRWMap_ReadHeavy(b *testing.B) {
	m := newRWMutexMap()
	for i := 0; i < 8; i++ {
		m.Store(i, i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Load(i % 8)
	}
}

// ---------- 场景2 key 变动：每次写全新 key（sync.Map 软肋）----------
func BenchmarkSyncMap_KeyChurn(b *testing.B) {
	var m sync.Map
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Store(i, i) // 每个 key 只写一次，dirty 不断重建、misses 频繁触发提升
	}
}

func BenchmarkRWMap_KeyChurn(b *testing.B) {
	m := newRWMutexMap()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Store(i, i)
	}
}

// ---------- 场景3 写多读少：反复覆盖固定的少数 key ----------
func BenchmarkSyncMap_WriteHeavy(b *testing.B) {
	var m sync.Map
	for i := 0; i < 8; i++ {
		m.Store(i, i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Store(i%8, i) // 已存在的 key，走 entry 原子替换
	}
}

func BenchmarkRWMap_WriteHeavy(b *testing.B) {
	m := newRWMutexMap()
	for i := 0; i < 8; i++ {
		m.Store(i, i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Store(i%8, i)
	}
}

// ---------- 场景4 读多写少但键集较大（128 个稳定 key）----------
func BenchmarkSyncMap_LargeStable(b *testing.B) {
	var m sync.Map
	for i := 0; i < 128; i++ {
		m.Store(i, i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Load(i % 128)
	}
}

func BenchmarkRWMap_LargeStable(b *testing.B) {
	m := newRWMutexMap()
	for i := 0; i < 128; i++ {
		m.Store(i, i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Load(i % 128)
	}
}

// ---------- 场景5 并发读：sync.Map 的无锁读主场 ----------
func BenchmarkSyncMap_ConcurrentRead(b *testing.B) {
	var m sync.Map
	for i := 0; i < 8; i++ {
		m.Store(i, i)
	}
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			m.Load(i % 8)
			i++
		}
	})
}

func BenchmarkRWMap_ConcurrentRead(b *testing.B) {
	m := newRWMutexMap()
	for i := 0; i < 8; i++ {
		m.Store(i, i)
	}
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			m.Load(i % 8)
			i++
		}
	})
}
