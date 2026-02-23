package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
)

func main() {

	fmt.Println("Hello World")
	const url = "http://localhost:3000"

	response, err := http.Get(url)

	if err != nil {
		panic(err)
	}

	fmt.Println(response.Body)
	defer response.Body.Close()

	var responseString strings.Builder
	content, _ := ioutil.ReadAll(response.Body)
	byteCoount, _ := responseString.Write(content)

	fmt.Println("Byte Count is ", byteCoount)
	fmt.Println(responseString.String())

	fmt.Println(string(content))
}
