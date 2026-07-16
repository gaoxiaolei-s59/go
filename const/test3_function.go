package main

import "fmt"

func tool(a string, b int) int {
	fmt.Println("a = ", a)
	fmt.Println("b = ", b)
	c := 100
	return c
}

func tool2(a int, b int) (t1 int, t2 int) {

	t1 = a
	t2 = b
	return
}

func main() {
	c1, c2 := tool2(100, 200)
	println(c1, c2)
	fmt.Println(c1, c2, 100)

}
