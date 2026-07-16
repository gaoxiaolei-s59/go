package main

import "fmt"

//func printArray10Count(myArray [10]int) {
//	for index, value := range myArray {
//		fmt.Println(index, value)
//		fmt.Printf("type is %T\n", value)
//	}
//}

func main() {
	myMap := make(map[string]string)
	myMap["Chian"] = "BeiJing"
	myMap["USA"] = "NewYork"
	myMap["JAPAN"] = "Tokyo"
	for key, value := range myMap {
		fmt.Print(key, "=", value)
	}

	delete(myMap, "Chian")
	for key, value := range myMap {
		fmt.Print(key, "=", value)
	}
	myMap["USA"] = "test"

}
