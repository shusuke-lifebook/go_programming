package main

import (
	"fmt"
	"net/url"
)

func main() {
	base, _ := url.Parse("http://example.com/fdsfi")
	reference, _ := url.Parse("/text?a=1&b=1")
	endpoint := base.ResolveReference(reference).String()
	fmt.Println(endpoint)
}
