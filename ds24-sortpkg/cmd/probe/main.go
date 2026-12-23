package main

import (
	"fmt"
	"os"

	ds24 "ds24-sortpkg"
)

func main() {
	out := ds24.Probe()
	fmt.Print(out)
	if len(os.Args) > 1 {
		if err := os.WriteFile(os.Args[1], []byte(out), 0644); err != nil {
			panic(err)
		}
	}
}
