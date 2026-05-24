package main

import "fmt"

func sum(nums ...int) (s int, s2 int) {
	for _, value := range nums {
		s += value
		s2 += 2 * value
	}

	return
}

func main() {
	s, s2 := sum([]int{1, 2, 3, 4, 5}...)
	fmt.Println(s, s2)
}
