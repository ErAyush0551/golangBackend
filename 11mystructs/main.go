package main

import "fmt"

type Person struct {
    Name string
    Age  int
}

func main() {
    fmt.Println("Structs in Go")

    // Creating a struct instance
    person1 := Person{Name: "Alice", Age: 30}
    fmt.Println("Person:", person1)
    fmt.Println("Name:", person1.Name)
    fmt.Println("Age:", person1.Age)

    // Modifying struct fields
    person1.Age = 31
    fmt.Println("Updated Age:", person1.Age)
}