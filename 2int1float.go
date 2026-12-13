package main

import "fmt"

func main() {
	var num1 int
	var num2 int
	var num3 float64

	fmt.Print("Enter first integer: ")
	fmt.Scan(&num1)

	fmt.Print("Enter second integer: ")
	fmt.Scan(&num2)

	fmt.Print("Enter floating-point number: ")
	fmt.Scan(&num3)

	fmt.Println("First Integer:", num1)
	fmt.Println("Second Integer:", num2)
	fmt.Println("Floating-Point Number:", num3)
}
