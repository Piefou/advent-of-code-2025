package main

import "fmt"
import "os"

func main() {

	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Print(string(data))
}