package main

import "fmt"

// "fmt"

func main() {
	x := 2
	if x < 3 {
		fmt.Println("true")
	} else if x > 4 {
		fmt.Println("false")
	} else if x > 7 {
		fmt.Println("false")
	} else {
		fmt.Println("stop")
	}
}
