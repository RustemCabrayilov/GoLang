package main

import (
	"fmt"
	"log"
)

func main() {
	// log.Fatal("Something went wrong")
	defer fmt.Println("Cleanup")
	defer func() {
		if r := recover(); r != nil {
			log.Println("Recovered from panic:",r)
		}
	}()
	var input int
	fmt.Println("Enter a number:")
	_, err := fmt.Scanln(&input)
	if err != nil {
		panic(err)
	}
}
