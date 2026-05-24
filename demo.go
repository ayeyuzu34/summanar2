package main

import "fmt"

func main() {
	arr := [...][3]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}
	test(arr)
	fmt.Println(arr)

}

func test(arr [3][3]int) {
	arr[0] = [3]int{100, 100, 100}
}
