package main

import (
	"fmt"
	"reflect"
	"sync"
)

func main() {
	t := reflect.TypeOf(sync.Map{})
	fmt.Println("sync.Map size=", t.Size(), "fields=", t.NumField())
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		fmt.Printf("%d %-10s type=%-28s offset=%d size=%d\n", i, f.Name, f.Type.String(), f.Offset, f.Type.Size())
	}
}
