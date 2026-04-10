package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Print("Please enter your name: ")
	reader := bufio.NewReader(os.Stdin)
	fullName, err := reader.ReadString('\n')
	if err != nil {
		fmt.Printf("error: %s\n", err)
		return
	}
	fullName = strings.TrimSpace(fullName)

	fmt.Printf("Hello %s, welcome here\n", fullName)
}
