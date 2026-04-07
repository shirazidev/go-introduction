package main

import (
	"fmt"
)

func main() {
	const name, age = "امیرحسین", 22
	fmt.Printf("%s is %d years old.\n", name, age)
	fmt.Printf("%s is %d years old.\n and the type is %p , %p \n", name, age, name, age)
	fmt.Printf(`
	I
	Love
	You Go Lang!!!! 
	and this is elon musk btw
	😘
	`)
	// It is conventional not to worry about any
	// error returned by Printf.

}
