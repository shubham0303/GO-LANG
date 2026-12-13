package main

import "fmt"

func main() {
	var quantity int = 5
	var price float64 = 99.50

	total := float64(quantity) * price

	fmt.Println("Quantity:", quantity)
	fmt.Println("Price:", price)
	fmt.Println("Total Price:", total)
}