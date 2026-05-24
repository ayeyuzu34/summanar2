package main

import "fmt"

func main() {
	a := "h"

	switch a {
	case "a", "b", "c":
		fmt.Println("a is a, b, or c")
	default:
		fmt.Println("default")
	}
}
