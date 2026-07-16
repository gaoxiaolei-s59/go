package main

import "fmt"

const (
	BEIJING = 10 * iota
	SHANGHAI
)

func main() {
	const length int = 10

	fmt.Println(BEIJING)
	fmt.Print(SHANGHAI)

}
