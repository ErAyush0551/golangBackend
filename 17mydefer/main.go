package main
import "fmt"

func main(){

	defer fmt.Println("Hello world")
	defer fmt.Println("two")
	defer fmt.Println("three")
	fmt.Println("defer in golang")
	mydefer()

}

func mydefer(){
	for i := 0; i < 5; i++ {
		defer fmt.Println(i)
	}
}

//we know fuctions are executed in the order they are called but defer functions are executed in reverse order. 
//so the output of this program will be

//defer in golang
//three
//two
//Hello world

//last in first out