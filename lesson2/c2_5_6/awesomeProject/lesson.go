package main

import (
	"log"
	"os"
)

func main() {
	_, err := os.Open("fdafdsafa")
	if err != nil {
		log.Fatalln("Exit", err)
	}
	log.Println("logging!")
}
