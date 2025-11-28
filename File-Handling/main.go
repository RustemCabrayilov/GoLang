package main

import (
	functions "File-Handling/Functions"
	student "File-Handling/Student"
	"fmt"
)

func main() {
	data := []student.Student{}
	path := "Docs/all-students.txt"
main_loop:
	for {
		fmt.Println("Add-creating new student")
		fmt.Println("Save-saving students to file")
		fmt.Println("Quit-to exit the process")
		fmt.Println("Count-to count characters of the students file")
		fmt.Println("Delete-to remove the students file")
		fmt.Println("Exist-to check whether the students file exist or not")
		var action string
		fmt.Scanln(&action)
		switch action {
		case "add":
			newStudent := student.CreateWithScan()
			data = append(data, newStudent)
		case "save":
			student.SaveToFile(data)
		case "quit":
			break main_loop
		case "count":
			fmt.Println(functions.CountCharacters(path))
		case "delete":
			fmt.Println(functions.DeleteFile(path))
		case "exist":
			fileExists, _ := functions.FileExists(path)
			fmt.Println(fileExists)
		case "file-info":
			size,time ,err := functions.FileStats(path)
			if(err!=nil){
				panic(err)
			}
			fmt.Printf("Size:%d \n Time:%s \n",size,time)
		case"copy-file":
			err:=functions.CopyFile(path,"Docs/all-students-copy")
			if(err!=nil){
				panic(err)
			}
		}
	}
}
