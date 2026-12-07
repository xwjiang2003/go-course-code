package main

import (
	"fmt"

	"ds11map"
)

func main() {
	fmt.Println(ds11map.TraceGrow(60))
	fmt.Println(ds11map.TraceBucket())
	fmt.Println(ds11map.TraceSplit())
	fmt.Println(ds11map.TraceOverflow())
	fmt.Println(ds11map.TraceIter())
}
