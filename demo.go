package main

import (
	"fmt"
	"strconv"
)

func main() {
	x := "100011000"
	y, err := strconv.ParseInt(x, 2, 0)
	fmt.Println(y, err)
}
