package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {

	welcome := "hello"
	fmt.Println(welcome)

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Enter A Number")
	number, err := reader.ReadString('\n')

	fmt.Println(number)
	fmt.Printf("Type is %T ", number)
	fmt.Println(err)

}
