package lib

import "fmt"

// 当前提供的接口
func Lib1Test() {
	fmt.Println("lib1Test")
}

func init() {
	fmt.Println("init1")
}
