package main

import (
	"fmt"
	"net/url"
	
)	

 const myurl = "https://lco.dev:3000/learn?coursename=reactjs&paymentid=gh_29"

func main() {
	fmt.Println("Urls in golang")
	fmt.Println(myurl)

	//parsing urls

// result,_:= url.Parse(myurl)

// fmt.Println(result.Scheme)
// fmt.Println(result.Host)
// fmt.Println(result.Path)
// fmt.Println(result.RawQuery)

partsofurl := &url.URL{
	Scheme: "https",
	Host: "lco.dev",
    Path: "/tutcss",
	RawQuery: "user=hitesh",
}

	anotherURL := partsofurl.String()
	fmt.Println(anotherURL)
	



}
