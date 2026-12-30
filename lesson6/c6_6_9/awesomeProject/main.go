package main

import (
	"fmt"
	"regexp"
)

func main() {
	r2 := regexp.MustCompile("^/(edit|save|view)/([a-z0-9]+)$")
	fs := r2.FindString("e/view/test")
	fmt.Println(fs)
}
