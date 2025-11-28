package main

import (
	"fmt"
	"strings"
)

func main() {
	//  var ages [5]int= [5]int{21,22,23,24,25}
	var ages = [5]int{21, 22, 23, 24, 25}
	names := [3]string{"Rustam", "Ali", "Mesut"}
	names[2] = "Berkcan"
	firstname := names[0]
	fmt.Println(ages, len(ages))
	fmt.Println(names, len(names))
	fmt.Println(firstname)
	//slices (use arrays under the hood)
	var scores = []int{90, 80, 70, 60, 50}
	scores = append(scores, 100)
	fmt.Println(scores, len(scores))
	// slice ranges
	rangeOne := scores[0:4]
	rangeTwo := scores[3:]
	rangeThree := scores[0:4]
	rangeOne = append(rangeOne, 110)
	fmt.Println(rangeOne)
	fmt.Println(rangeTwo)
	fmt.Println(rangeThree)

	// another way for us to create slices
	countries := make([]int, 1, 2)            //[0] length 1 capacity 2
	fmt.Println("Length: ", len(countries))   //1
	fmt.Println("Capacity: ", cap(countries)) //2
	countries = append(countries, 10, 20)     //[0,10,20]
	fmt.Println("After appending elements")
	fmt.Println("Length: ", len(countries))   //3
	fmt.Println("Capacity: ", cap(countries)) //4
	// maps
	var subjects = map[string]int{
		"Math":    90,
		"Science": 80,
		"English": 70,
	}
	delete(subjects, "English")
	fmt.Println(subjects)
	numbers := make(map[string]int)
	fmt.Println(numbers)
	val, ok := subjects["Math"]
	fmt.Println("Value:", val, "Exists:", ok)
	numbers["hundred"] = 100
	fmt.Println(numbers)
	numbers["twohundred"] = 200
	fmt.Println(numbers)
	delete(numbers, "hundred")
	fmt.Println(numbers)

	// Word count exercise
	sentence := "hello , today we are learning go language and coding in go language. We are enjoying go language."
	words := strings.Split(sentence, " ")
	wordCounts := make(map[string]int)
	for _, w := range words {
		wordCounts[w] = wordCounts[w] + 1
	}
	for word, count := range wordCounts {
		fmt.Printf("%s: %d\n", word, count)
	}
	tasks()
}
