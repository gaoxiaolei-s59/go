package main

import (
	"fmt"
)

func main() {
	fmt.Println("main start")
	c := make(chan int, 3)

	go func() {
		defer fmt.Println("子进程结束")
		for i := 0; i < 3; i++ {
			c <- i
			fmt.Printf("len = %d, cap = %d\n", len(c), cap(c))
		}
	}()

	for i := 0; i < 3; i++ {
		num := <-c
		fmt.Printf("num = %d\n", num)
		fmt.Printf("len = %d, cap = %d\n", len(c), cap(c))
	}

	fmt.Println("main end")
}
