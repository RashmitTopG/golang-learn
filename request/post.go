package main

import (
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"net/url"
	"strings"
)

func PostReq() {

	const myUrl = "http://localhost:3000/post"

	requestBody := strings.NewReader(`{"message":"Hello World"}`)

	response, err := http.Post(myUrl, "application/json", requestBody)
	if err != nil {
		panic(err)
	}
	defer response.Body.Close()

	content, err := io.ReadAll(response.Body)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(content))

}

func PostFormRequest() {

	const myUrl = "http://localhost:3000/post"
	data := url.Values{}
	data.Add("firstName", "Rashmit")
	data.Add("lastName", "Goat")
	data.Add("email", "rashmit449@gmail.com")

	response, err := http.PostForm(myUrl, data)

	if err != nil {
		panic(err)
	}

	content, _ := ioutil.ReadAll(response.Body)
	fmt.Println(string(content))

	defer response.Body.Close()

}
