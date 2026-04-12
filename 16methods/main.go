package main

import "fmt"

type person struct {
	name string
	age  int
}

func (p person) greet() {
	fmt.Println("Hello my name is", p.name)
}

func (p *person) setAge(newage int) {
	p.age = newage
}

func main() {

	fmt.Println("Methods in Go")

	p1 := person{name: "John", age: 30}

	p1.greet()

	fmt.Println("Before:", p1.age)

	p1.setAge(35)

	fmt.Println("After:", p1.age)
}