package main

func test(pointerSlice *[]*int) {
	values := *pointerSlice

	for _, value := range values {
		*value
	}
}

func main() {
	a := 1
	b := 2
	values := &[]*int{&a, &b}
}
