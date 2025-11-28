package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("Control Statements Examples")
	number := 5
	if number < 10 {
		fmt.Println("Number is less than 10")
	} else {
		fmt.Println("Number is 10 or greater")
	}
	for i := 0; i < 5; i++ {
		fmt.Println("Iteration:", i)
	}
	i := 0
	for i < 5 {
		fmt.Println("While-like loop iteration:", i)
		i++
	}
	i = 0
	for {
		fmt.Println("While-like loop iteration:", i)
		i++
		if i >= 5 {
			break
		}
	}
	letters := map[string]int{"a": 1, "b": 2, "c": 3}
	for key, value := range letters {
		fmt.Printf("Key %s, Value %d\n", key, value)
	}
	//Switch statement example
	switch hour := time.Now().Hour(); {
	case hour < 12:
		fmt.Println("Good Morning!")
	case hour < 17:
		fmt.Println("Good afternoon!")
	default:
		fmt.Println("Good evening!")
	}

	day := 1
	switch day {
	case 1:
		fmt.Println("Monday")
		fallthrough
	case 2:
		fmt.Println("Tuesday")
	case 3:
		fmt.Println("Wednesday")
	case 4:
		fmt.Println("Thursday")
	case 5:
		fmt.Println("Friday")
	case 6:
		fmt.Println("Saturday")
	case 7:
		fmt.Println("Sunday")
	}
	//FizBuzz
	for i := 0; i <= 100; i++ {
		switch true{
		case i%3 == 0 && i%5 == 0:
			fmt.Println("FizzBuzz")
		case i%3 == 0:
			fmt.Println("Fizz")
		case i%5 == 0:
			fmt.Println("Buzz")
		default:
			fmt.Println(i)
		}
	}
}
