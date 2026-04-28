package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	fmt.Println("files in golang")
	content := "this needs to go in a file - golang"

	file, err := os.Create("./mylcogofile.txt")

	if err != nil {
		panic(err)
	}

	length ,err := io.WriteString(file,content)

	if err != nil {
		panic(err)
	}	

	fmt.Println("length is ", length)
	 defer file.Close()

	 

}