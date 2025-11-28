package main

import (
	"fmt"
	"math"
)

type Shape interface {
	area() float64
}
type Circle struct {
	radius float64
}
type Rect struct {
	width  float64
	height float64
}

func (c Circle) area() float64 {
	return math.Pi * c.radius * c.radius
}
func (r Rect) area() float64 {
	return r.width * r.height
}
func getArea(s Shape) float64 {
	return s.area()
}
func main() {
	c1 := Circle{5}
	r1 := Rect{3, 4}
	shapes := []Shape{c1, r1}
	fmt.Println(shapes)
	for _, shape := range shapes {
		fmt.Println(getArea(shape))
	}
}
