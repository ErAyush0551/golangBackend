package main
import "fmt"

func main() {
	fmt.Println(" LOOPS IN GO")

	// for i := 0; i < 5; i++ {
	// 	fmt.Println("Value of i is ", i)

	// i := 1


 // while loop in go is implemented using for loop
// for i <= 5 {
//     fmt.Println(i)
//     i++
// }

nums := []int{10, 20, 30}

for index, value := range nums {
    fmt.Println(index, value)
}

		
	}
