package main

import "fmt"

func main() {
	n := make([]int, 0)
	var c []int
	fmt.Printf("len=%d cap=%d value=%v\n", len(n), cap(n), n)
	fmt.Printf("len=%d cap=%d value=%v\n", len(c), cap(c), c)
}
