package main

import (
	"fmt"
)

func main() {
	// shorthand := operator (it infers the type from the assigned value and not globally just in the function)
	name := "Ali"
	age := 20
	fmt.Printf("Hello, %s.\nYou are %d years old.", name, age)
	// var keyword (explicitly declare the type)
	var country string = "USA"
	fmt.Printf("\nYou are from %s.", country)
	var height float32
	height = 5.9
	var isStudent bool = true
	fmt.Printf("\nAre you a student? %t", isStudent)
	fmt.Printf("\nYour height is %.1f feet.", height)
	fmt.Printf("\nYou are from %s.", country)
	//const keyword (value that cannot be changed and is fixed)
	const hourPerDay = 24
	const daysInWeek int = 7
	//calculator
	const sum = hourPerDay + daysInWeek
	var sub = hourPerDay - daysInWeek
	var mul = hourPerDay * daysInWeek
	var div = hourPerDay / daysInWeek

	fmt.Printf("\nThe sum of %d and %d is %d", hourPerDay, daysInWeek, sum)
	fmt.Printf("\nThe subtraction of %d and %d is %d", hourPerDay, daysInWeek, sub)
	fmt.Printf("\nThe divison of %d and %d is %d", hourPerDay, daysInWeek, mul)
	fmt.Printf("\nThe multiplication of %d and %d is %d", hourPerDay, daysInWeek, div)
	const pi = 3.14
	const euler = 2.71
	const result = pi + euler
	var result2 float32 = pi - euler
	const result3 = pi / euler
	fmt.Printf("\nThree results are,%.2f,%.2f,%.2f\n", result3, result2, result)
	xor:=sub^mul
	fmt.Println(xor)
}
