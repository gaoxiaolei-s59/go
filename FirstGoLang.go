package main

import "fmt"

func main() {
	fmt.Println("Hello World")
	var name string

	name = "jack"
	println(name)

	var age = 18
	fmt.Println(age)
	fmt.Println("%T\n", age)

	var (
		vv int    = 100
		tt string = "sk"
	)

	fmt.Println(vv)
	fmt.Println(tt)
}
