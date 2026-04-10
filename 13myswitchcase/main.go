package main
import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	fmt.Println("switch case in go")

	rand.Seed(time.Now().UnixNano())
	diceNumber := rand.Intn(6) + 1
	fmt.Println("Value of dice number is ", diceNumber)

	switch diceNumber {
	case 1:
		fmt.Println("You got 1 and you can open ")
	case 2:
		fmt.Println("You got 2")
	case 3:
		fmt.Println("You got 3")
		//fallthrough:- it will execute the next case even if the condition is not satisfied
	case 4:
		fmt.Println("You got 4")
	case 5:
		fmt.Println("You got 5")
	case 6:
		fmt.Println("You got 6 now you can roll dice again")
		default:
		fmt.Println("Invalid dice number")
	}

}