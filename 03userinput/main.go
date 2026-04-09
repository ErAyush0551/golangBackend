package main

import (
	"fmt"
	"bufio"
	"os"
)

func main() {
	welcomeMsg := "Welcome to Go programming!"
	fmt.Println(welcomeMsg)

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter your name: ")
	name, _ := reader.ReadString('\n')
	fmt.Printf("Hello, %s! Nice to meet you.\n", name)
}