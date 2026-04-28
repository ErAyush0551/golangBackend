package main

import (
	"fmt"
	"ioutil"
	"net/http"
)

const url = "https://lco.dev:3000"

func main() {
	fmt.Println("web request in golang")

	response, err := http.Get(url)

	if err != nil {
		panic(err)
	}
	fmt.Printf("response is of type %T\n", response)


	defer response.Body.Close() // we need to close the response body after we are done with it to free up resources
   
	databytes,err := ioutil.ReadAll(response.Body)

	if err != nil {
		panic(err)
	}
	content := string(databytes)
	fmt.Println(content)

}

