package main

import (
	"fmt"
	"net/url"
)

func main() {

	fmt.Println("Hello World")
	const myurl = "https://www.google.com/hello"

	fmt.Println(myurl)

	// Result
	result, err := url.Parse(myurl)

	if err != nil {
		panic(err)
	}

	fmt.Println(result.Scheme)
	fmt.Println(result.Host)
	fmt.Println(result.Path)
	fmt.Println(result.RawQuery)
	fmt.Println(result.RawPath)

	partsOfUrl := &url.URL{
		Scheme: "https",
		Host:   "google.com",
		Path:   "bye",
	}

	var newUrl string = partsOfUrl.String()
	fmt.Println(newUrl)

}
