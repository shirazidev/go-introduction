package main

import (
	"fmt"
	"os"
)

func main() {
	// fmt.Printf("Hello, %s\n", "World") معادل
	fmt.Fprintf(os.Stdout, "hello, %s\n", "world")

	fmt.Fprintf(os.Stderr, "Error: Something went wrong\n")

	file, _ := os.Create("logs.txt")
	defer file.Close()
	fmt.Fprintf(file, "this is a log entry")
}
