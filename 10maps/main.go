package main

import "fmt"

func main() {
	fmt.Println("Welcome to maps in golang")

	language := make(map[string]string)
	language["Go"] = "Backend"
	language["Python"] = "Data Science"
	language["JavaScript"] = "Frontend"

	fmt.Println(language)

	delete(language, "Python")
	fmt.Println(language)

	// Looping through maps
	for key, vlaue :=range language {
		fmt.Printf("The key is %v and the value is %v\n", key, vlaue)	
	}
}