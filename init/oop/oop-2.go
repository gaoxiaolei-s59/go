package main

import "fmt"

type animal interface {
	sleep()
	getColor() string
	getType() string
}

type dog struct {
	animal
	color string
	type_ string
}

func (dog dog) getColor() string {
	return dog.color
}

func (dog dog) sleep() {
	fmt.Println("dog sleep")
}

func (dog dog) getType() string {
	return dog.type_
}

func showAnimal(a animal) {
	a.sleep()
	fmt.Println(a.getColor())
	fmt.Println(a.getType())
}

func main() {
	var d dog

	showAnimal(d)
}
