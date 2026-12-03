package main

import (
	"fmt"

	d "ds06append"
)

func main() {
	fmt.Println("=== []int cap sequence (0 -> 1300 appends) ===")
	fmt.Println(d.FormatCaps(d.CapSequence(0, 1300)))

	fmt.Println("=== []byte cap sequence (0 -> 1300 appends) ===")
	fmt.Println(d.FormatCaps(d.CapSequenceByte(0, 1300)))

	fmt.Println("=== []Pair(16B) cap sequence (0 -> 1300 appends) ===")
	fmt.Println(d.FormatCaps(d.CapSequencePair(0, 1300)))

	fmt.Println("=== batch append: initCap=8, append 1000 at once ===")
	fmt.Println("newCap =", d.AppendOne(8, 1000))

	fmt.Println("=== nextslicecap model: oldCap -> newcap (newLen=oldCap+1) ===")
	for _, c := range []int{1, 2, 4, 8, 16, 128, 255, 256, 257, 320, 448, 512, 1024} {
		fmt.Printf("%d -> %d\n", c, d.NextCapModel(c+1, c))
	}

	fmt.Println("=== address changes with cap growth ===")
	r := d.TraceWithAddr(0, 1300)
	for i, c := range r.Caps {
		fmt.Printf("cap=%-5d addr=%x\n", c, r.Addrs[i])
	}
}
