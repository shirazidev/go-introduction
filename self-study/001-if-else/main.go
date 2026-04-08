package main

import (
	"fmt"
)

func main() {
	score := 96
	if score >= 96 {
		fmt.Printf("your score is %v , you're a top student\n", score)
	} else if score == 95 {
		fmt.Printf("your score is %v , you're a great student\n", score)
	}
}
