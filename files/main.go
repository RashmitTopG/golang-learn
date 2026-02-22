package main

import (
	"fmt"
	"io"
	"io/ioutil"
	"os"
)

func main() {
	fmt.Println("Hello World")
	var content string = "This is my Content"

	file, err := os.Create("./content.txt")

	if err != nil {
		panic(err)
	}

	length, err := io.WriteString(file, content)

	if err != nil {
		panic(err)
	}

	fmt.Println(length)
	fmt.Printf("Type is %T\n", length)
	defer file.Close()
	readFile("./content.txt")
}

func readFile(filename string) {

	databytes, err := ioutil.ReadFile(filename)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(databytes))
	fmt.Printf("The type of data is %T\n", databytes)

}
