package main

import (
	"fmt"
)

func calcArea(width int, height int) int {
	return width * height
}
func test(x int) {
	fmt.Println(x)
}

func add(x, y int) {
	fmt.Println(x + y)
}
func functionAsParameter(myFunc func(int, int)) {
	fmt.Println("Passing add function as parameter:")
	myFunc(3, 4)
}
func returningFunction(s string) func() {
	return func() {
		fmt.Println(s)
	}
}
func takeFunctionReturnFunction(paramFunc func(int, int)) func(int, int) int {
	paramFunc(5, 5)
	return calcArea

}

// Returning multiple values
func multipleValues(x, y int) (int, int) {
	return x, y
}
func namedFunctions(x, y int) (z1, z2 int) {
	//Defer keyword is like final we'd use it for cutting connections or cleaning up resources
	defer fmt.Println("Named function executed")
	z1 = x + y
	z2 = x - y
	fmt.Println("Before return")
	return
}

func maxOfSlice(numbers []int) int {
	var max int = numbers[0]
	for _, value := range numbers {
		if value > max {
			max = value
		}
	}
	return max
}
func minOfSlice(numbers []int) int {
	min := numbers[0]
	for _, value := range numbers {
		if value < min {
			min = value
		}
	}
	return min
}
func minMaxAvg(numbers []int) (min int, max int, avg float32) {
	max = numbers[0]
	min = numbers[0]
	sum := 0
	for _, value := range numbers {
		if value > max {
			max = value
		}
		if value < min {
			min = value
		}
		sum += value
	}
	avg = float32(sum) / float32(len(numbers))
	return
}
func main() {
	var width int
	var height int
	fmt.Println("Enter width")
	fmt.Scanln(&width)
	fmt.Println("Enter height")
	fmt.Scanln(&height)
	area := calcArea(width, height)
	fmt.Println("Area is:", area)
	test(10)
	x := add // We can assign function reference to a variable
	x(6, 8)
	fmt.Println(multipleValues(5, 4))
	fmt.Println(namedFunctions(5, 4))
	test := func() {
		fmt.Println("Parameterless anonymous function executed")
	}
	test()
	anonymousFunc := func(x int) int {
		return x * -1
	}(8)
	fmt.Println("Anonymous function with parameter:", anonymousFunc)
	functionAsParameter(add)
	returningFunction("hello")()
	a := returningFunction("GoLang")
	a()
	//Lab max and min
	numbers := []int{34, 56, 12, 89, 2, 5, 78}
	fmt.Println("Max value in slice is:", maxOfSlice(numbers))
	fmt.Println("Max value in slice is:", minOfSlice(numbers))
	min, max, avg := minMaxAvg(numbers)
	fmt.Printf("Min: %d Max: %d Avg: %.2f\n", min, max, avg)
	fmt.Println(takeFunctionReturnFunction(add)(5, 10))
}
