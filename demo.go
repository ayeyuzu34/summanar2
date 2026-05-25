package main

import "fmt"

type Number interface {
	int | float64 | uint
}

func add[T Number](x T, y T) T {
	var sum T = x + y
	return sum
}

func main() {
	value := add(2, 3)
	value2 := add(uint(2), uint(9))
	value3 := add(34.5, 54.3)
	fmt.Println(value, value2, value3)
}
