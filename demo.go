package main

import "fmt"

type Shape interface {
	getPerimeter() uint
}

type Square struct {
	width uint
}

func (s Square) getPerimeter() uint {
	return 4 * s.width
}

type Triangle struct {
	a uint
	b uint
	c uint
}

func (t Triangle) getPerimeter() uint {
	return t.a + t.b + t.c
}

func (t Triangle) getSides() []uint {
	return []uint{t.a, t.b, t.c}
}

func isEvenPerimeter(shape Shape) bool {
	return shape.getPerimeter()%2 == 0
}

func main() {
	var shapes []Shape = []Shape{Triangle{1, 2, 3}, Square{10}}
	parimeters := uint(0)

	for _, shape := range shapes {
		parimeters += shape.getPerimeter()
	}

	fmt.Println(parimeters)
}
