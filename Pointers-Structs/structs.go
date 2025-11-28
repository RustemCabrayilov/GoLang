package main

import "fmt"

type Point struct {
	x int
	y int
}
type Circle struct {
	radius float64
	center *Point
}

func changeStruct(p *Point) {
	p.x = 10
}
func structs() {
	fmt.Println("Structs")
	p1 := Point{x: 1, y: 3}
	p1.x = 5
	fmt.Println("Point 1:", p1)
	changeStruct(&p1)
	fmt.Println("Point 1 after changeStruct function:", p1)
	p2 := &Point{x: 2, y: 5}
	c1:=Circle{4.56, p2}
	fmt.Println(c1)
	fmt.Println(c1.center.x)



	
}
