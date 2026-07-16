package main

import (
	"fmt"
	"reflect"
)

type User1 struct {
	Name string `json:"name"`
	age  int    `json:"age"`
}

func findTag(arg interface{}) {
	t := reflect.TypeOf(arg)

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		tagString := field.Tag.Get("json")

		fmt.Printf("字段名：%s，JSON 标签：%s\n", field.Name, tagString)
	}
}

func main() {
	user := User1{
		Name: "gaoxiaolei",
		age:  18,
	}

	findTag(user)
}
