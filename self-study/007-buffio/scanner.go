package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	fmt.Println("Write a sentence, then press enter to continue: ")

	scanner := bufio.NewScanner(os.Stdin)

	if scanner.Scan() {
		line := scanner.Text()
		fmt.Printf("you entered \"%s\"\n ", line)
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Error reading standard input:", err)
	}
}
