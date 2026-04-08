package main

import "fmt"

func main() {
	var name string
	var age int

	fmt.Printf("Please enter name : ")
	fmt.Scanln(&name)

	fmt.Printf("Please enter age : ")
	fmt.Scanln(&age)

	fmt.Printf("name : %s , age : %d \n", name, age)
}
