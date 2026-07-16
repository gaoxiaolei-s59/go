package main

import "fmt"

type Human struct {
	name string
	sex  int
}

type Hero struct {
	name string
	Ad   int
}

func (this *Hero) setName(name string) {
	this.name = name
}

func (this *Hero) setAd(ad int) {
	this.Ad = ad
}

func (this *Hero) getName() string {
	return this.name
}

func (this Hero) show() {
	fmt.Println("Name: ", this.getName())
	fmt.Println("Ad: ", this.Ad)
}

func main() {
	hero := Hero{name: "gxl", Ad: 100}
	hero.show()
	hero.setName("lisi")
	hero.show()
}
