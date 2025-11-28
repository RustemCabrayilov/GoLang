package main

import (
	"fmt"
)

func changeValue(str *string) {
	*str = "changed"

}
func changeValue2(str string) {
	str = "changed"
}
func main() {
	x := 7
	y := &x
	fmt.Println(x, y)
	*y = 9
	fmt.Println(x, y)
	fmt.Println("-----")
	a := "original"
	fmt.Println(a)
	changeValue2(a)
	fmt.Println(a)
	fmt.Println("-----")
	fmt.Println(a)
	changeValue(&a)
	fmt.Println(a)
	structs()
	methods()
}
