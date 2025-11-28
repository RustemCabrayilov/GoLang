package student

import (
	functions "File-Handling/Functions"
	"fmt"
	"strings"
)

type Student struct {
	Name     string
	Surname  string
	Lectures []string
}

func Add(name string, surname string, lectures []string) Student {
	return Student{name, surname, lectures}
}
func SaveToFile(students []Student) {
	path := "Docs/all-students.txt"
	file, err := functions.Createfile(path)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	for _, student := range students {
		content := fmt.Sprintf("Name:%s\nSurname:%s\nLectures:%s\n\n", student.Name, student.Surname, student.Lectures)
		_, err := file.WriteString(content)
		if err != nil {
			panic(err)
		}
	}
	fmt.Println("Document saved")
}
func CreateWithScan() (s Student) {
	fmt.Println("Name:")
	fmt.Scanln(&s.Name)
	fmt.Println("Surname:")
	fmt.Scanln(&s.Surname)
	fmt.Println("Lectures:")
	var lectures string
	fmt.Scanln(&lectures)
	s.Lectures = strings.Split(lectures, ",")
	return
}
