package main

import (
	"fmt"
)

func add(x int, y int) int {
	return x + y
}

func main() {
	fmt.Printf("%b \n %v\n", add(100, 50000), add(100, 50000))
	fmt.Println(sayHelloName("AmirHossein"))
}

func sayHelloName(name string) string {
	return "Hello, " + name + "!"
}
