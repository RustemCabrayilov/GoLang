package main

import (
	"fmt"
	"strings"
)

func tasks() {
	fmt.Println("Task1")
	numbers := []int{1, 3, 4, 5, 6}
	var sum int
	for _, num := range numbers {
		sum += num
	}
	fmt.Println("The sum of 5 numbers is:", sum)

	fmt.Println("Task2")
	var max int = numbers[0]
	for _, num := range numbers {
		if num > max {
			max = num
		}
	}
	fmt.Println("The maximum number is:", max)
	fmt.Println("Task3")
	reverseNumbers := make([]int, len(numbers))
	for j, _ := range reverseNumbers {
		reverseNumbers[j] = numbers[len(numbers)-1-j]
		fmt.Println(numbers[len(numbers)-1-j])
	}
	fmt.Println("The reversed slice is:", reverseNumbers)
	fmt.Println("Task4")
	var count int
	for _, num := range numbers {
		if num%2 == 0 {
			count++
		}
	}
	fmt.Println("The count of even numbers is:", count)
	fmt.Println("Task5")
	var isSorted bool = true
	for i := 0; i < len(numbers)-1; i++ {
		if numbers[i] > numbers[i+1] {
			isSorted = false
		}
	}
	fmt.Println("Is the slice sorted in ascending order?", isSorted)

	fmt.Println("Task6")
	numbers = []int{1, 3, 4, 5, 6, 7, 8, 9, 10}
	index := 2
	insertNumber := 99
	numbers = append(numbers[:index], (append([]int{insertNumber}, numbers[index:]...))...)
	fmt.Println("After inserting 99 at index 2:", numbers)
	fmt.Println("Task7")
	numbers = append(numbers[:index], numbers[index+1:]...)
	fmt.Println("After deleting element at index 2:", numbers)
	fmt.Println("Task8")
	duplicateNumbers := []int{1, 2, 2, 3, 4, 4, 5}
	counts := make(map[int]int)
	for _, val := range duplicateNumbers {
		counts[val]++
	}
	uniqueNumbers := make([]int, 0)
	for num, _ := range counts {

		uniqueNumbers = append(uniqueNumbers, num)

	}
	fmt.Println("Unique numbers are:", uniqueNumbers)
	fmt.Println("Task9")
	hundredNumbers := make([]int, 0)
	for i := 0; i < 100; i++ {
		fmt.Println("Capacity of slice with 100 numbers:", cap(hundredNumbers))
		hundredNumbers = append(hundredNumbers, i+1)
		fmt.Println("Array:", hundredNumbers)
	}
	fmt.Println("Task10")
	for _, num := range hundredNumbers {
		if num > 9 {
			fmt.Println("Numbers greater than 9 are:", num)
		}
	}
	fmt.Println("Task11")
	wordSlice := []string{"apple", "banana", "apple", "orange", "banana", "apple"}
	wordCounts := make(map[string]int)
	for _, word := range wordSlice {
		wordCounts[word]++
	}
	fmt.Println("Word counts are:", wordCounts)
	fmt.Println("Task12")
	letters := map[string]int{
		"A": 25,
		"B": 20,
		"C": 60,
	}
	max = letters["A"]
	var maxKey string
	for key, val := range letters {
		if val > max {
			max = val
			maxKey = key
		}
	}
	fmt.Println("The letter with the highest value is:", maxKey, "with value:", max)
	fmt.Println("Task13")
	var input string
	fmt.Scanln(&input)
	input = strings.ToUpper(input)
	_, ok := letters[input]
	fmt.Println("Your input exists?", ok)
}
