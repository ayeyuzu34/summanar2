package main

import "fmt"

func main() {
	sl := []string{"hello", "world", "hi"}
	test(sl)
	fmt.Println(sl)
}

func test(arr []string) {
	arr[0] = "changed this"
}
