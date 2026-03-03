package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {

	fmt.Println("Enter a Number:")

	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')

	input = strings.TrimSpace(input) 
	// TrimSpace removes \n and extra spaces
	// input type = string

	// -------------------------------
	// 1️⃣ Using strconv.Atoi()
	// -------------------------------

	num1, err := strconv.Atoi(input)
	// Atoi = ASCII to Integer
	// Returns: (int, error)
	// Simpler function
	// Base is ALWAYS 10 (decimal)
	// Bit size depends on system (32-bit or 64-bit)

	if err != nil {
		panic(err)
	}

	fmt.Println("Using Atoi:", num1)
	fmt.Printf("Type: %T\n", num1) // int


	// -------------------------------
	// 2️⃣ Using strconv.ParseInt()
	// -------------------------------

	num2, err := strconv.ParseInt(input, 10, 64)
	// ParseInt parameters:
	// 1) string to convert
	// 2) base (10 = decimal, 2 = binary, 16 = hex)
	// 3) bit size (8,16,32,64)
	//
	// Returns: (int64, error)
	// More flexible
	// You control base and size

	if err != nil {
		panic(err)
	}

	fmt.Println("Using ParseInt:", num2)
	fmt.Printf("Type: %T\n", num2) // int64
}