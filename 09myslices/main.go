package main
import "fmt"


func main() {
	fmt.Println("Welcome to slices in golang")
	
	var fruitList = []string{"Apple", "Tomato", "Peach"}
	fmt.Printf("Type of fruitList is %T\n", fruitList)

	fruitList = append(fruitList, "mango","banana")
	fmt.Println("fruitList is ", fruitList)

	fruitList = append(fruitList[1:3])
	fmt.Println("fruitList is ", fruitList)


	//remove a value from slice based on index
	var courses = []string{"reactjs", "javascript", "swift", "python", "ruby"}
	fmt.Println("courses are ", courses)
	var index int = 2
	courses = append(courses[:index], courses[index+1:]...)
	fmt.Println("courses are ", courses)
	
	
}