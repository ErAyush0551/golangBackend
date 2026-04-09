package main

import "fmt"

func main() {
	fmt.Println("Welcome to pointers in golang")

	// var ptr *int
	// fmt.Println("Value of pointer is ", ptr)

	myNumber  := 33

	var ptr = &myNumber

	fmt.Println("Value of actual pointer is :",ptr)
	fmt.Println("Value of actual pointer is :",*ptr)




}