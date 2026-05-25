package main

import "fmt"

type Sport struct {
	name     string
	position string
}

type Person struct {
	name     string
	age      uint
	favSport []Sport
}

func main() {
	p1 := Person{name: "Tim", age: 23, favSport: []Sport{{"Soccer", "D"}}}
	fmt.Println(p1.favSport[0].position)
}
