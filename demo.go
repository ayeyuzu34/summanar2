package main

import "fmt"

func main() {
	str := "hello world"

	for _, char := range str {
		fmt.Printf("%c", char)
	}
}
