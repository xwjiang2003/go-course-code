package ds13

import (
	"reflect"
	"sync"
)

// reflectLayout 返回 sync.Map 的字段名列表，用于核对当前是否处于经典实现。
func reflectLayout() []string {
	t := reflect.TypeOf(sync.Map{})
	out := make([]string, 0, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		out = append(out, t.Field(i).Name)
	}
	return out
}
