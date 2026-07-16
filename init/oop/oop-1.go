//
//
//import "fmt"
//
//type Human struct {
//	name string
//	sex  string
//}
//
//func (this *Human) getName() string {
//	return this.name
//}
//
//func (this *Human) Walk() {
//	fmt.Println("Human.Walk()")
//
//}
//
//func (this *Human) Eat() {
//	fmt.Println("Human.Eat()")
//}
//
//func (this *Human) getSex() string {
//	return this.sex
//}
//
//func (this Human) show() {
//	fmt.Println("Name:", this.name)
//	fmt.Println("Sex" + this.sex)
//}
//
//type SuperMan struct {
//	Human
//	level int
//}
//
//func (this *SuperMan) getLevel() int {
//	return this.level
//}
//
//func main() {
//	var s SuperMan
//	s.name = "gaoxiaolei"
//	s.level = 1
//
//	s.show()
//	s.Walk()
//	s.Eat()
//
//}
