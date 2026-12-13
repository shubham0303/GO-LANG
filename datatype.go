package main

import "fmt"

func main() {
	var a = 25
	var b = 25.5
	var c = "25"
	var d = true
	var e = 'A'

	fmt.Printf("25 is of type %T\n", a)
	fmt.Printf("25.5 is of type %T\n", b)
	fmt.Printf("\"25\" is of type %T\n", c)
	fmt.Printf("true is of type %T\n", d)
	fmt.Printf("'A' is of type %T\n", e)
}