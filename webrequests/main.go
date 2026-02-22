package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

const url = "https://www.google.com"

func main() {
	fmt.Println("Hello World")
	response, error := http.Get(url)

	var x int = 10
	fmt.Println(x)
	b := 10
	fmt.Println(b)
	const hello string = "Rashmit"

	if error != nil {
		panic(error)
	} else {
		fmt.Printf("The type of response is %T\n", response)
		fmt.Println(response)

		// Caller Responsibility to close the connection
		defer response.Body.Close()
	}

	databytes, err := ioutil.ReadAll(response.Body)

	if err != nil {
		panic(err)
	} else {
		fmt.Println(string(databytes))
	}
}
