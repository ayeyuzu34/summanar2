package main

import (
	"fmt"
)

func r(ch chan bool) {
	<-ch
}

func main() {
	ch := make(chan bool)
	go r(ch)
	ch <- true
	ch <- true
	fmt.Println("Done")
}
