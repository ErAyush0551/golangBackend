package main
import "fmt"

func main() {
	result := add(10, 20)

	// result = proAdder(10, 20, 30, 40, 50)


	fmt.Println(" FUNCTIONS IN GO")
	fmt.Println("Result:", result)

	fmt.Println("Result of proAdder:", proAdder(10, 20, 30, 40, 50))


}

func add (a int, b int) int {
	return a + b
	

}

func proAdder (values ...int ) int {
	total := 0
	for _ ,value := range values {
		total += value
	}	 
	return total
}