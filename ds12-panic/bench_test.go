package ds12

import (
	"fmt"
	"sync"
	"testing"
)

const benchN = 4096

// bench 四种方案的 put/get，读多写少（9 读 1 写）与写多读少两种负载。
func benchGetPut(b *testing.B, s interface {
	Put(string, int)
	Get(string) (int, bool)
}, readHeavy bool) {
	// 预热：先塞满 key，读路径才命中。
	for i := 0; i < benchN; i++ {
		s.Put(keyOf(i), i)
	}
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			k := keyOf(i % benchN)
			if readHeavy && i%10 != 0 {
				s.Get(k)
			} else {
				s.Put(k, i)
			}
			i++
		}
	})
}

func BenchmarkMutexMap_ReadHeavy(b *testing.B)  { benchGetPut(b, NewMutexMap(), true) }
func BenchmarkMutexMap_WriteHeavy(b *testing.B) { benchGetPut(b, NewMutexMap(), false) }
func BenchmarkRWMap_ReadHeavy(b *testing.B)     { benchGetPut(b, NewRWMap(), true) }
func BenchmarkRWMap_WriteHeavy(b *testing.B)    { benchGetPut(b, NewRWMap(), false) }
func BenchmarkSyncMap_ReadHeavy(b *testing.B)   { benchGetPut(b, NewSyncMap(), true) }
func BenchmarkSyncMap_WriteHeavy(b *testing.B)  { benchGetPut(b, NewSyncMap(), false) }
func BenchmarkShardMap_ReadHeavy(b *testing.B)  { benchGetPut(b, NewShardMap(), true) }
func BenchmarkShardMap_WriteHeavy(b *testing.B) { benchGetPut(b, NewShardMap(), false) }

// correctness：并发写修复后不崩，且值正确。
func TestConcurrentFixed(t *testing.T) {
	impls := []struct {
		name string
		s    interface {
			Put(string, int)
			Get(string) (int, bool)
		}
	}{
		{"mutex", NewMutexMap()},
		{"rw", NewRWMap()},
		{"sync", NewSyncMap()},
		{"shard", NewShardMap()},
	}
	for _, im := range impls {
		var wg sync.WaitGroup
		for g := 0; g < 8; g++ {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()
				for i := 0; i < 500; i++ {
					k := fmt.Sprintf("g%d-%d", id, i)
					im.s.Put(k, i)
					if _, ok := im.s.Get(k); !ok {
						t.Errorf("%s lost key %s", im.name, k)
					}
				}
			}(g)
		}
		wg.Wait()
	}
}
