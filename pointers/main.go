package main

import "fmt"

func main() {

	fmt.Println("Hello World")

	var ptr *int
	fmt.Println(ptr)

	myNum := 23
	ptr2 := &myNum

	fmt.Println(ptr2)
	fmt.Println(*ptr2)
	*ptr2 = *ptr2 + 25

	fmt.Println(*ptr2)
	fmt.Println(myNum)

}
