package main

import (
	"log"
	"os"
)

func main() {
	file, err := os.Open("./lesson.go")
	if err != nil {
		log.Fatalln("Error!")
	}
	defer file.Close()
	data := make([]byte, 100)
	count, err := file.Read(data)
	if err != nil {
		log.Fatalln("Error!")
	}
	log.Println(count, string(data))

	if err = os.Chdir("test"); err != nil {
		log.Fatalln("Error")
	}
}
