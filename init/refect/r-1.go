package main

import (
	"fmt"
	"reflect"
)

func reflectNum(arg interface{}) {
	fmt.Println(reflect.TypeOf(arg))
	fmt.Println(reflect.ValueOf(arg))

}

func reflectType(arg interface{}) {
	inputType := reflect.TypeOf(arg)
	fmt.Println(inputType)
	inputValue := reflect.ValueOf(arg)
	fmt.Println(inputValue)
	for i := 0; i < inputType.NumField(); i++ {
		field := inputValue.Field(i)
		value := field.Interface()
		fmt.Printf("%s: %v\n", inputType.Field(i).Name, value)
	}
}

type user struct {
	Id   int
	name string
}

func main() {
	user := user{1, "jack"}
	reflectType(user)
}
