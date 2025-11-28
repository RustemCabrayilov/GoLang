package main

import "fmt"

type Student struct {
	name   string
	grades []int
	age    int
}
type Class struct {
	students []*Student
}

func (s Student) getAge() int {
	return s.age
}
func (s *Student) setAge(age int) {
	s.age = age
}

func methods() {
	s1 := Student{"Rustam", []int{1, 2, 3}, 20}
	fmt.Println(s1)
	s1.setAge(7)
	fmt.Println(s1)
	c1 := Class{students: []*Student{&s1}}
	fmt.Println(c1.students[0])
	c1.students[0].setAge(19)
	fmt.Println(c1.students[0])
	fmt.Println(c1.students[0].getAge())
}
