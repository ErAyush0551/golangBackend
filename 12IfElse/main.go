package main
import "fmt"

func main() {
	fmt.Println("IF ELSE IN GO")
	var result string

	loginCount:= 5
	
	if loginCount < 10 {
		result = "Regular user"
	}else if loginCount < 20 {
		result = "Watch out "
	}else{
		result ="exactly 25 logins"
	}
	fmt.Println(result)

	if num:= 20; num<10{
		fmt.Println("num is less than 10")
	}else{
		fmt.Println("num is greater than 10")
	}


}
